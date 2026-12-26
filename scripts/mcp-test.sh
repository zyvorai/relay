#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Live proof of the agent-safety story with the real binaries: an agent-role key drives revati-mcp,
# proposes an action, and NOTHING runs until a person approves it. Also proves the agent key cannot
# approve or run actions itself, and that an auto-approving policy does not apply to the agent.
#
#   scripts/mcp-test.sh            # MCP_REVATI_PORT (default 18795)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PORT="${MCP_REVATI_PORT:-18795}"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/revati-mcp-test.XXXXXX")"
REVATI_PID=""
cleanup() { [[ -n "$REVATI_PID" ]] && kill "$REVATI_PID" 2>/dev/null || true; wait 2>/dev/null || true; rm -rf "$WORK"; }
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; tail -n 20 "$WORK/revati.log" >&2 || true; exit 1; }

if (ss -ltn 2>/dev/null || netstat -an 2>/dev/null) | grep -qE "[:.]${PORT}[[:space:]].*LISTEN"; then echo "port $PORT is in use; set MCP_REVATI_PORT" >&2; exit 1; fi

echo "== build =="
(cd "$ROOT/backend" && go build -o "$WORK/revati" ./cmd/revati && go build -o "$WORK/revati-mcp" ./cmd/revati-mcp)
REVATI_TENANT=demo REVATI_DEMO=true REVATI_DEMO_USER=demo REVATI_DEMO_PASSWORD=demo REVATI_JWT_SECRET=mcp-test REVATI_STORAGE=memory \
  REVATI_ACTION_TARGETS='farm-controller=mock://farm-controller' REVATI_ADDR="127.0.0.1:$PORT" "$WORK/revati" >"$WORK/revati.log" 2>&1 &
REVATI_PID=$!
for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null && break; sleep 0.25; done
curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null || fail "revati did not start"

BASE="http://127.0.0.1:$PORT"
jget() { python3 -c "import json,sys; print(json.load(sys.stdin)['$1'])"; }
ADMIN=$(curl -fsS -X POST "$BASE/v1/auth/login" -H 'content-type: application/json' -d '{"username":"demo","password":"demo"}' | jget token)
AGENT=$(curl -fsS -X POST "$BASE/v1/api-keys" -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' -d '{"name":"planner","role":"agent"}' | jget key)
put() { curl -fsS -X PUT "$BASE/v1/policies/$1" -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' -d "$2" >/dev/null; }
put mcp-single '{"name":"MCP single","event_types":["mcp.single"],"severities":[],"initial_channels":["fcm"],"ack_required":true,"ack_timeout_seconds":600,"max_attempts":3,"enabled":true,"approval":"single","verify_action":true}'
put mcp-auto '{"name":"MCP auto","event_types":["mcp.auto"],"severities":["warning"],"initial_channels":["fcm"],"ack_required":false,"ack_timeout_seconds":600,"max_attempts":3,"enabled":true,"approval":"auto"}'

export BASE ADMIN AGENT WORK
echo "== drive revati-mcp as the agent =="
python3 -I - <<'PY' || fail "mcp scenario"
import json, os, subprocess, sys, time, urllib.request, urllib.error

base, admin, agent, work = os.environ["BASE"], os.environ["ADMIN"], os.environ["AGENT"], os.environ["WORK"]

def http(method, path, token, body=None):
    req = urllib.request.Request(base + path, method=method, data=None if body is None else json.dumps(body).encode(),
                                 headers={"Authorization": "Bearer " + token, "Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, json.loads(r.read() or b"{}")
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")

env = dict(os.environ, REVATI_URL=base, REVATI_TOKEN=agent, REVATI_MCP_NAME="planner")
p = subprocess.Popen([work + "/revati-mcp"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, env=env, text=True, bufsize=1)
n = 0
def rpc(method, params=None):
    global n
    n += 1
    p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": n, "method": method, "params": params or {}}) + "\n")
    p.stdin.flush()
    return json.loads(p.stdout.readline())
def tool(name, args):
    r = rpc("tools/call", {"name": name, "arguments": args})
    res = r["result"]
    return json.loads(res["content"][0]["text"]), res.get("isError", False)

assert rpc("initialize", {"protocolVersion": "2025-06-18"})["result"]["serverInfo"]["name"] == "zyvor-revati-mcp"
names = [t["name"] for t in rpc("tools/list")["result"]["tools"]]
assert sorted(names) == ["accept_event", "get_event_status", "list_events", "list_pending_approvals"], names

action = {"target": "farm-controller", "command": "irrigation.start", "payload": {"zone": "A4"}}

# 1. Proposal under a single-approval policy: accepted, notified, NOT executed.
out, err = tool("accept_event", {"type": "mcp.single", "severity": "high", "summary": "Zone A4 dry", "idempotency_key": "mcp-live-1", "recommended_action": action})
assert not err and out["created"], out
eid = out["event_id"]
again, _ = tool("accept_event", {"type": "mcp.single", "severity": "high", "idempotency_key": "mcp-live-1"})
assert again["created"] is False and again["event_id"] == eid, again
time.sleep(4)  # give the workers every chance to (wrongly) run it
st, acts = http("GET", "/v1/actions", admin)
assert not [a for a in acts["items"] if a["event_id"] == eid], "an action ran without approval"
status, _ = tool("get_event_status", {"event_id": eid})
assert status["event_content"]["state"] in ("awaiting_ack", "notifying", "accepted"), status
assert status["event_content"]["actions"] == [] and status["event_content"]["approvals"] == []
pend, _ = tool("list_pending_approvals", {})
assert eid in [e["event_id"] for e in pend["event_content"]["events"]], pend

# 2. The agent key itself cannot approve, run, or replay.
for label, (method, path, body) in {
    "approve": ("POST", f"/v1/events/{eid}/ack", {"decision": "approve"}),
    "acknowledge": ("POST", f"/v1/events/{eid}/ack", {"decision": "acknowledge"}),
    "run an action": ("POST", f"/v1/events/{eid}/actions", action),
    "replay": ("POST", f"/v1/events/{eid}/replay", {"stage": "notify", "reason": "x"}),
}.items():
    code, _ = http(method, path, agent, body)
    assert code == 403, f"{label}: agent got {code}, want 403"
assert not [a for a in http("GET", "/v1/actions", admin)[1]["items"] if a["event_id"] == eid]

# 3. A person approves; only then does it run, and the agent can watch it finish.
code, _ = http("POST", f"/v1/events/{eid}/ack", admin, {"decision": "approve", "note": "mcp live test"})
assert code == 200, code
deadline = time.time() + 60
while time.time() < deadline:
    status, _ = tool("get_event_status", {"event_id": eid})
    if status["event_content"]["state"] == "verified":
        break
    time.sleep(1)
else:
    raise SystemExit("event never reached verified after approval: " + json.dumps(status))
c = status["event_content"]
assert [a["command"] for a in c["actions"]] == ["irrigation.start"] and c["approvals"], c

# 4. Auto-approval: a person's event under an auto policy runs by itself; the agent's never does.
auto = {"type": "mcp.auto", "severity": "warning", "recommended_action": action}
code, h = http("POST", "/v1/events", admin, dict(auto, idempotency_key="auto-human-1", data={"recommended_action": action}))
assert code == 202, (code, h)
hid = h["event"]["id"]
out, err = tool("accept_event", {"type": "mcp.auto", "severity": "warning", "idempotency_key": "auto-agent-1", "recommended_action": action})
assert not err, out
aid = out["event_id"]
deadline = time.time() + 60
while time.time() < deadline:
    acts = http("GET", "/v1/actions", admin)[1]["items"]
    if [a for a in acts if a["event_id"] == hid]:
        break
    time.sleep(1)
else:
    raise SystemExit("control failed: the human's auto-policy event never ran")
time.sleep(4)
acts = http("GET", "/v1/actions", admin)[1]["items"]
assert not [a for a in acts if a["event_id"] == aid], "an agent proposal was auto-approved"
tl = http("GET", f"/v1/events/{aid}/timeline", admin)[1]["items"]
assert any(x["kind"] == "approval" and x["state"] == "auto_skipped" for x in tl), tl

p.stdin.close()
p.wait(timeout=10)
print("mcp live: ok")
PY
echo "MCP-TEST-PASS"
