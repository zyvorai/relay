#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Live proof of reply-to-acknowledge with the real revati binary. Tokens and Twilio signatures are
# produced here in Python from the documented algorithms, not by Go code, so this also shows the
# formats are implementable by someone else.
#
#   scripts/replyack-test.sh         # REPLYACK_REVATI_PORT (default 18797)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PORT="${REPLYACK_REVATI_PORT:-18797}"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/revati-replyack-test.XXXXXX")"
REVATI_PID=""
cleanup() { [[ -n "$REVATI_PID" ]] && kill "$REVATI_PID" 2>/dev/null || true; wait 2>/dev/null || true; rm -rf "$WORK"; }
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; tail -n 20 "$WORK/revati.log" >&2 || true; exit 1; }

if (ss -ltn 2>/dev/null || netstat -an 2>/dev/null) | grep -qE "[:.]${PORT}[[:space:]].*LISTEN"; then echo "port $PORT is in use; set REPLYACK_REVATI_PORT" >&2; exit 1; fi

echo "== build and start revati =="
(cd "$ROOT/backend" && go build -o "$WORK/revati" ./cmd/revati)
export BASE="http://127.0.0.1:$PORT" SECRET="replyack-live-secret-0123456789" SMS_TOKEN="twilio-live-token"
REVATI_TENANT=demo REVATI_DEMO=true REVATI_DEMO_USER=demo REVATI_DEMO_PASSWORD=demo REVATI_JWT_SECRET="$SECRET" REVATI_STORAGE=memory \
  REVATI_PUBLIC_BASE_URL="$BASE" REVATI_SMS_AUTH_TOKEN="$SMS_TOKEN" REVATI_ADDR="127.0.0.1:$PORT" "$WORK/revati" >"$WORK/revati.log" 2>&1 &
REVATI_PID=$!
for _ in $(seq 1 60); do curl -sf "$BASE/healthz" >/dev/null && break; sleep 0.25; done
curl -sf "$BASE/healthz" >/dev/null || fail "revati did not start"

python3 -I - <<'PY' || fail "reply-to-ack scenario"
import base64, hashlib, hmac, json, os, time, urllib.parse, urllib.request, urllib.error

base, secret, sms_token = os.environ["BASE"], os.environ["SECRET"].encode(), os.environ["SMS_TOKEN"].encode()

def http(method, path, token=None, body=None, raw=None, headers=None):
    h = dict(headers or {})
    if token:
        h["Authorization"] = "Bearer " + token
    data = raw
    if body is not None:
        data = json.dumps(body).encode()
        h["Content-Type"] = "application/json"
    req = urllib.request.Request(base + path, method=method, data=data, headers=h)
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.read(), dict(r.headers)
    except urllib.error.HTTPError as e:
        return e.code, e.read(), dict(e.headers)

def j(method, path, token=None, body=None):
    c, b, _ = http(method, path, token, body)
    return c, (json.loads(b) if b else {})

tok = j("POST", "/v1/auth/login", None, {"username": "demo", "password": "demo"})[1]["token"]

# --- an independent implementation of the link format ---------------------------------------------
def b64(x): return base64.urlsafe_b64encode(x).rstrip(b"=").decode()
def link_token(event, who="", ttl=3600, key=secret):
    k = hmac.new(key, b"revati/reply-link/v1", hashlib.sha256).digest()
    claims = {"t": "demo", "e": event, "x": int(time.time()) + ttl}
    if who:
        claims["w"] = who
    raw = json.dumps(claims, separators=(",", ":")).encode()
    return b64(raw) + "." + b64(hmac.new(k, raw, hashlib.sha256).digest())

def twilio(url, form, token=sms_token):
    s = url + "".join(k + form[k] for k in sorted(form))
    return base64.b64encode(hmac.new(token, s.encode(), hashlib.sha1).digest()).decode()

def sms(frm, body, signed=True, tenant="demo"):
    form = {"From": frm, "Body": body, "To": "+15550000000"}
    path = "/v1/inbound/sms?tenant=" + tenant
    h = {"Content-Type": "application/x-www-form-urlencoded"}
    if signed:
        h["X-Twilio-Signature"] = twilio(base + path, form)
    c, b, _ = http("POST", path, raw=urllib.parse.urlencode(form).encode(), headers=h)
    return c, b.decode()

def state(eid): return j("GET", f"/v1/events/{eid}", tok)[1].get("event", {}).get("state")
def timeline(eid): return j("GET", f"/v1/events/{eid}/timeline", tok)[1]["items"]
def wait_for(pred, what, timeout=20):
    end = time.time() + timeout
    while time.time() < end:
        v = pred()
        if v:
            return v
        time.sleep(0.3)
    raise SystemExit("timed out waiting for " + what)
def has_ack(eid): return any(x["kind"] == "ack" for x in timeline(eid))

# Two long-timeout policies so nothing escalates mid-test: one that pages Ann by sms, one by fcm.
for pid, ch, typ in [("ra-fcm", "fcm", "replyack.fcm"), ("ra-sms", "sms", "replyack.sms"), ("ra-sms2", "sms", "replyack.sms2")]:
    c, o = j("PUT", f"/v1/policies/{pid}", tok, {"name": pid, "event_types": [typ], "severities": [], "initial_channels": [ch],
        "initial_targets": [{"kind": "contact", "id": "ann"}], "ack_required": True, "ack_timeout_seconds": 600, "max_attempts": 3, "enabled": True})
    assert c in (200, 400), (c, o)
    if c == 400:  # contacts must exist before a policy may target them
        c, o = j("PUT", "/v1/contacts/ann", tok, {"name": "Ann", "channels": {"fcm": "tok-ann", "sms": "+1 (555) 010-0100"}})
        assert c == 200, (c, o)
        c, o = j("PUT", f"/v1/policies/{pid}", tok, {"name": pid, "event_types": [typ], "severities": [], "initial_channels": [ch],
            "initial_targets": [{"kind": "contact", "id": "ann"}], "ack_required": True, "ack_timeout_seconds": 600, "max_attempts": 3, "enabled": True})
        assert c == 200, (c, o)

def event(typ, key):
    c, o = j("POST", "/v1/events", tok, {"type": typ, "severity": "high", "idempotency_key": key})
    assert c == 202, (c, o)
    return o["event"]["id"]

def paged(eid): return wait_for(lambda: any(x["kind"] == "notification" for x in timeline(eid)), f"page for {eid}")

# --- 1. a link: GET never acts, POST acknowledges once, and only acknowledges -----------------------
e1 = event("replyack.fcm", "ra-1"); paged(e1)
t1 = link_token(e1, "ann")
c, body, hdr = http("GET", "/r/ack?t=" + urllib.parse.quote(t1))
assert c == 200 and b"replyack.fcm" in body and b'method="post"' in body, (c, body[:200])
assert hdr.get("Cache-Control") == "no-store" and hdr.get("Referrer-Policy") == "no-referrer", hdr
assert not has_ack(e1), "GET acknowledged the page"
# The action endpoint is POST-only. (Unmatched GETs fall through to the console page, so check the effect.)
c, body, _ = http("GET", "/v1/reply/ack?t=" + urllib.parse.quote(t1))
assert b'"acknowledged"' not in body, "GET reached the action endpoint"
assert not has_ack(e1)

c, body, _ = http("POST", "/v1/reply/ack?t=" + urllib.parse.quote(t1))
assert c == 200 and json.loads(body)["acknowledged"] is True, (c, body)
assert has_ack(e1) and state(e1) == "acknowledged", state(e1)
assert [x["actor"] for x in timeline(e1) if x["kind"] == "ack"] == ["link:ann"]
c, body, _ = http("POST", "/v1/reply/ack?t=" + urllib.parse.quote(t1))
assert c == 200 and json.loads(body)["acknowledged"] is False, "second tap should be a no-op"
assert not any(x["kind"] in ("approval", "action") for x in timeline(e1)), "a link must not approve or act"

# --- 2. bad links do nothing ----------------------------------------------------------------------
e2 = event("replyack.fcm", "ra-2"); paged(e2)
good = link_token(e2, "ann"); body_part, sig = good.split(".")
for name, bad in {
    "expired": link_token(e2, "ann", ttl=-5),
    "wrong key": link_token(e2, "ann", key=b"some-other-long-enough-secret!!"),
    "other event's signature": link_token(e1, "ann").split(".")[0] + "." + sig,
    "unsigned": body_part,
    "garbage": "not-a-token",
}.items():
    c, b, _ = http("POST", "/v1/reply/ack?t=" + urllib.parse.quote(bad))
    assert c == 400, (name, c, b)
assert not has_ack(e2), "a bad link acknowledged"

# Close e2 with its real link so exactly the two SMS pages are open for Ann below.
assert http("POST", "/v1/reply/ack?t=" + urllib.parse.quote(good))[0] == 200 and has_ack(e2)

# --- 3. SMS ---------------------------------------------------------------------------------------
e3 = event("replyack.sms", "ra-3"); paged(e3)
e4 = event("replyack.sms2", "ra-4"); paged(e4)
assert sms("+15550100100", "ACK", signed=False)[0] == 403, "unsigned SMS accepted"
assert sms("+15550100100", "ACK", tenant="other")[0] == 200  # signed for that URL, but no such tenant
assert not has_ack(e3) and not has_ack(e4)
c, r = sms("+1 555 999 0000", "ACK")
assert c == 200 and "not registered" in r and not has_ack(e3), (c, r)
c, r = sms("+15550100100", "hello")
assert "Reply ACK" in r and not has_ack(e3), r
c, r = sms("+15550100100", "ACK")  # two open pages: must not guess
assert "2 pages are open" in r and not has_ack(e3) and not has_ack(e4), r
code = e4[-4:]
c, r = sms("+1 (555) 010-0100", "ack " + code.upper())
assert c == 200 and "Acknowledged: replyack.sms2" in r and has_ack(e4) and not has_ack(e3), r
assert [x["actor"] for x in timeline(e4) if x["kind"] == "ack"] == ["sms:ann"]
assert not any(x["kind"] in ("approval", "action") for x in timeline(e4))
c, r = sms("+15550100100", "OK")
assert "Acknowledged: replyack.sms" in r and has_ack(e3), r

print("reply-to-ack live: ok")
PY
echo "REPLYACK-TEST-PASS"
