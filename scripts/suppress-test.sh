#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Live proof of alert noise control with the real revati binary: repeats are folded under the first
# event, a silence mutes paging (and stops when expired), a related open event inhibits others, muted
# events stay accepted and visible with the reason on their timeline, and "send again" pages by hand.
#
#   scripts/suppress-test.sh       # SUPPRESS_REVATI_PORT (default 18797)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PORT="${SUPPRESS_REVATI_PORT:-18797}"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/revati-suppress-test.XXXXXX")"
REVATI_PID=""
cleanup() { [[ -n "$REVATI_PID" ]] && kill "$REVATI_PID" 2>/dev/null || true; wait 2>/dev/null || true; rm -rf "$WORK"; }
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; tail -n 20 "$WORK/revati.log" >&2 || true; exit 1; }

if (ss -ltn 2>/dev/null || netstat -an 2>/dev/null) | grep -qE "[:.]${PORT}[[:space:]].*LISTEN"; then echo "port $PORT is in use; set SUPPRESS_REVATI_PORT" >&2; exit 1; fi

echo "== build and start revati =="
(cd "$ROOT/backend" && go build -o "$WORK/revati" ./cmd/revati)
REVATI_TENANT=demo REVATI_DEMO=true REVATI_DEMO_USER=demo REVATI_DEMO_PASSWORD=demo REVATI_JWT_SECRET=suppress-test REVATI_STORAGE=memory \
  REVATI_ADDR="127.0.0.1:$PORT" "$WORK/revati" >"$WORK/revati.log" 2>&1 &
REVATI_PID=$!
for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null && break; sleep 0.25; done
curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null || fail "revati did not start"
export BASE="http://127.0.0.1:$PORT"

python3 -I - <<'PY' || fail "suppression scenario"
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
agent = http("POST", "/v1/api-keys", tok, {"name": "planner", "role": "agent"})[1]["key"]

pol = {"name": "Noise", "event_types": ["alert.live", "sensor.live", "site.live"], "severities": [], "initial_channels": ["fcm"], "ack_required": True,
       "ack_timeout_seconds": 600, "max_attempts": 3, "enabled": True, "group_by": ["type", "tag.site"], "group_window_seconds": 300}
assert http("PUT", "/v1/policies/noise", tok, pol)[0] == 200
assert http("PUT", "/v1/policies/noise-bad", tok, dict(pol, group_by=["nonsense"]))[0] == 400

def post(key, typ="alert.live", site="north", **data):
    c, o = http("POST", "/v1/events", tok, {"type": typ, "severity": "high", "idempotency_key": key, "tags": {"site": site}, "data": data})
    assert c == 202, (c, o)
    return o["event"]["id"]

def detail(eid):
    return http("GET", f"/v1/events/{eid}", tok)[1]

def settle(eid, timeout=30):
    """Wait until the publish stage has decided: the event is either suppressed or has been notified."""
    deadline = time.time() + timeout
    while time.time() < deadline:
        d = detail(eid)
        if d["event"]["state"] == "suppressed" or d["notifications"]:
            return d
        time.sleep(0.4)
    raise SystemExit(f"event {eid} never settled: {detail(eid)['event']['state']}")

# 1. Grouping: a storm of repeats pages once.
ids = [post(f"storm-{i}") for i in range(4)]
ds = [settle(i) for i in ids]
paged = [d for d in ds if d["notifications"]]
folded = [d for d in ds if d["event"]["state"] == "suppressed"]
assert len(paged) == 1 and len(folded) == 3, f"want 1 paged and 3 folded, got {len(paged)} / {len(folded)}"
leader = paged[0]["event"]["id"]
for d in folded:
    assert d["event"]["tags"]["suppressed_by"] == "group:" + leader, d["event"]["tags"]
    assert d["notifications"] == [], "a folded repeat paged"
    assert any(t["kind"] == "suppress" and t["state"] == "group" for t in d["timeline"])
assert sum(1 for t in paged[0]["timeline"] if t["kind"] == "group" and t["state"] == "member") == 3
south = settle(post("storm-south", site="south"))
assert south["notifications"], "a different group must page"

# 2. A silence mutes a site, shows why, and stops when expired.
c, sil = http("POST", "/v1/silences", tok, {"name": "East works", "reason": "cable work at the east site", "matchers": [{"key": "tag.site", "op": "=", "value": "east"}],
                                           "to": (dt.datetime.now(dt.timezone.utc) + dt.timedelta(hours=2)).strftime("%Y-%m-%dT%H:%M:%SZ")})
assert c == 201 and sil["active"], (c, sil)
assert http("POST", "/v1/silences", agent, {"reason": "x", "matchers": [{"key": "type", "op": "=", "value": "x"}], "to": "2030-01-01T00:00:00Z"})[0] == 403, "an agent must not be able to silence"
muted = settle(post("east-1", site="east"))
assert muted["event"]["state"] == "suppressed" and muted["notifications"] == []
assert muted["event"]["tags"]["suppressed_by"] == "silence:" + sil["id"]
reason = [t["message"] for t in muted["timeline"] if t["kind"] == "suppress"][0]
assert "cable work at the east site" in reason and "Nobody was paged" in reason, reason
assert http("POST", f"/v1/silences/{sil['id']}/expire", tok)[1]["active"] is False
after = settle(post("east-2", site="east"))
assert after["notifications"], "after the silence ended the event must page"

# 3. The escape hatch: page a suppressed event by hand. State stays suppressed (a replay moves nothing).
c, o = http("POST", f"/v1/events/{muted['event']['id']}/replay", tok, {"stage": "notify", "reason": "I do want to hear about this one"})
assert c == 202, (c, o)
deadline = time.time() + 20
while time.time() < deadline and not detail(muted["event"]["id"])["notifications"]:
    time.sleep(0.4)
d = detail(muted["event"]["id"])
assert d["notifications"], "send again did not page"
assert d["event"]["state"] == "suppressed"

# 4. Inhibition: while a site is down, its sensors are hidden; other sites are not.
c, o = http("PUT", "/v1/inhibitions/site-down", tok, {"name": "Site down hides sensors", "source": [{"key": "type", "op": "=", "value": "site.live"}],
                                                      "target": [{"key": "type", "op": "=", "value": "sensor.live"}], "equal": ["tag.site"]})
assert c == 200, (c, o)
down = settle(post("down-west", typ="site.live", site="west"))
assert down["notifications"], "the cause must page"
hidden = settle(post("sensor-west", typ="sensor.live", site="west"))
assert hidden["event"]["state"] == "suppressed" and hidden["event"]["tags"]["suppressed_by"].startswith("inhibit:site-down:" + down["event"]["id"])
visible = settle(post("sensor-south", typ="sensor.live", site="south"))
assert visible["notifications"], "another site's sensor must still page"

# 5. Nothing was lost: every event is still accepted and listed.
items = http("GET", "/v1/events?limit=100", tok)[1]["items"]
assert len([e for e in items if e["idempotency_key"].startswith(("storm-", "east-", "down-", "sensor-"))]) == 4 + 1 + 2 + 1 + 2, len(items)
print("suppression live: ok")
PY
echo "SUPPRESS-TEST-PASS"
