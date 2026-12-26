#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Live proof of on-call routing with the real revati binary: a page goes to whoever is on call when it
# is sent, a cover (override) redirects it, an escalation pages the schedule's current person, and a
# schedule with nobody on shift still pages the event's own recipient instead of dropping the page.
#
#   scripts/oncall-test.sh         # ONCALL_REVATI_PORT (default 18796)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PORT="${ONCALL_REVATI_PORT:-18796}"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/revati-oncall-test.XXXXXX")"
REVATI_PID=""
cleanup() { [[ -n "$REVATI_PID" ]] && kill "$REVATI_PID" 2>/dev/null || true; wait 2>/dev/null || true; rm -rf "$WORK"; }
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; tail -n 20 "$WORK/revati.log" >&2 || true; exit 1; }

if (ss -ltn 2>/dev/null || netstat -an 2>/dev/null) | grep -qE "[:.]${PORT}[[:space:]].*LISTEN"; then echo "port $PORT is in use; set ONCALL_REVATI_PORT" >&2; exit 1; fi

echo "== build and start revati =="
(cd "$ROOT/backend" && go build -o "$WORK/revati" ./cmd/revati)
REVATI_TENANT=demo REVATI_DEMO=true REVATI_DEMO_USER=demo REVATI_DEMO_PASSWORD=demo REVATI_JWT_SECRET=oncall-test REVATI_STORAGE=memory \
  REVATI_ADDR="127.0.0.1:$PORT" "$WORK/revati" >"$WORK/revati.log" 2>&1 &
REVATI_PID=$!
for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null && break; sleep 0.25; done
curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null || fail "revati did not start"
export BASE="http://127.0.0.1:$PORT"

python3 -I - <<'PY' || fail "on-call scenario"
import datetime as dt, json, os, time, urllib.request, urllib.error

base = os.environ["BASE"]

def http(method, path, token=None, body=None):
    h = {"Content-Type": "application/json"}
    if token:
        h["Authorization"] = "Bearer " + token
    req = urllib.request.Request(base + path, method=method, data=None if body is None else json.dumps(body).encode(), headers=h)
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, json.loads(r.read() or b"{}")
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")

tok = http("POST", "/v1/auth/login", None, {"username": "demo", "password": "demo"})[1]["token"]
iso = lambda d: d.strftime("%Y-%m-%dT%H:%M:%SZ")
now = dt.datetime.now(dt.timezone.utc)

for cid, name in [("ann", "Ann"), ("bob", "Bob"), ("cy", "Cy"), ("boss", "Boss")]:
    c, o = http("PUT", f"/v1/contacts/{cid}", tok, {"name": name, "channels": {"fcm": f"tok-{cid}"}})
    assert c == 200, (c, o)

# Ann is on call from yesterday for a long rotation; Bob follows her.
c, o = http("PUT", "/v1/schedules/primary", tok, {"name": "Primary", "timezone": "UTC", "layers": [
    {"name": "rotation", "participants": ["ann", "bob"], "start": iso(now - dt.timedelta(days=1)), "rotation": {"every": 30, "unit": "days"}}]})
assert c == 200, (c, o)
assert http("GET", "/v1/schedules/primary/oncall", tok)[1]["on_call"]["contact"] == "ann"

# A policy that pages the schedule first, and the boss when nobody acknowledges within 3 s.
pol = {"name": "On-call", "event_types": ["oncall.live"], "severities": [], "initial_channels": ["fcm"], "initial_targets": [{"kind": "schedule", "id": "primary"}],
       "ack_required": True, "ack_timeout_seconds": 3, "max_attempts": 3, "enabled": True,
       "escalations": [{"channel": "fcm", "after_seconds": 3, "targets": [{"kind": "contact", "id": "boss"}]}]}
c, o = http("PUT", "/v1/policies/oncall-live", tok, pol)
assert c == 200, (c, o)
# A policy may not point at something that does not exist.
bad = dict(pol, initial_targets=[{"kind": "team", "id": "nobody"}])
assert http("PUT", "/v1/policies/oncall-bad", tok, bad)[0] == 400

def recipients(eid, want, timeout=30):
    deadline = time.time() + timeout
    while time.time() < deadline:
        ns = http("GET", f"/v1/events/{eid}", tok)[1].get("notifications", [])
        got = sorted(n["template"] + ":" + n["recipient"] for n in ns)
        if got == want:
            return got
        time.sleep(0.5)
    raise SystemExit(f"event {eid}: recipients {got}, wanted {want}")

def event(key, **data):
    c, o = http("POST", "/v1/events", tok, {"type": "oncall.live", "severity": "high", "idempotency_key": key, "data": data})
    assert c == 202, (c, o)
    return o["event"]["id"]

# 1. The page goes to Ann; with no acknowledgement the escalation pages the boss.
e1 = event("oncall-1")
recipients(e1, ["escalation:tok-boss", "initial:tok-ann"])

# 2. Bob covers Ann for the next hour: the next page goes to Bob.
c, o = http("POST", "/v1/schedules/primary/overrides", tok, {"contact": "bob", "from": iso(now - dt.timedelta(minutes=5)), "to": iso(now + dt.timedelta(hours=1)), "note": "swap"})
assert c == 201, (c, o)
assert http("GET", "/v1/schedules/primary/oncall", tok)[1]["on_call"]["source"] == "override"
e2 = event("oncall-2")
recipients(e2, ["escalation:tok-boss", "initial:tok-bob"])

# 3. Remove the cover and Ann is back.
assert http("DELETE", f"/v1/schedules/primary/overrides/{o['id']}", tok)[0] == 200
e3 = event("oncall-3")
recipients(e3, ["escalation:tok-boss", "initial:tok-ann"])

# 4. A schedule with nobody on shift still pages: the event's own recipient is used, and the timeline says why.
c, o = http("PUT", "/v1/schedules/primary", tok, {"name": "Primary", "timezone": "UTC", "layers": [
    {"name": "rotation", "participants": ["ann"], "start": iso(now + dt.timedelta(days=30)), "rotation": {"every": 1, "unit": "days"}}]})
assert c == 200
e4 = event("oncall-4", recipient="event-token")
recipients(e4, ["escalation:tok-boss", "initial:event-token"])
tl = http("GET", f"/v1/events/{e4}/timeline", tok)[1]["items"]
assert any(x["kind"] == "oncall" and x["state"] == "fallback" for x in tl), tl
assert any(x["kind"] == "oncall" and "nobody on call" in x["message"] for x in tl), tl

# 5. What is in use cannot be deleted from under a policy.
assert http("DELETE", "/v1/schedules/primary", tok)[0] == 409
assert http("DELETE", "/v1/contacts/boss", tok)[0] == 409
print("oncall live: ok")
PY
echo "ONCALL-TEST-PASS"
