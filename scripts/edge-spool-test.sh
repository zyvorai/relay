#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Live proof of the edge spool with the real binaries: devices keep sending to relay-agent while
# the central Relay is unreachable, the agent is killed and restarted mid-outage, and when the
# Relay comes back every event arrives exactly once.
#
# The outage is made by freezing the Relay process (SIGSTOP). Requests already in flight are
# then processed AFTER the agent has given up on them, which is the "response lost, event
# processed" case: the agent retries with the same idempotency key and the Relay must dedupe.
#
#   scripts/edge-spool-test.sh
#
# Ports are kept off common ones so it can share a CI host: EDGE_RELAY_PORT (18792), EDGE_AGENT_PORT (18793).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RP="${EDGE_RELAY_PORT:-18792}"
AP="${EDGE_AGENT_PORT:-18793}"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/relay-edge-spool.XXXXXX")"
RELAY_PID="" AGENT_PID=""
cleanup() {
  [[ -n "$RELAY_PID" ]] && { kill -CONT "$RELAY_PID" 2>/dev/null || true; kill "$RELAY_PID" 2>/dev/null || true; }
  [[ -n "$AGENT_PID" ]] && kill "$AGENT_PID" 2>/dev/null || true
  wait 2>/dev/null || true
  rm -rf "$WORK"
}
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; echo "--- relay log (tail) ---" >&2; tail -n 15 "$WORK/relay.log" >&2 || true; echo "--- agent log (tail) ---" >&2; tail -n 15 "$WORK/agent.log" >&2 || true; exit 1; }

for port in "$RP" "$AP"; do
  if (ss -ltn 2>/dev/null || netstat -an 2>/dev/null) | grep -qE "[:.]${port}[[:space:]].*LISTEN"; then echo "port $port is in use; set EDGE_RELAY_PORT / EDGE_AGENT_PORT" >&2; exit 1; fi
done

echo "== build =="
(cd "$ROOT/backend" && go build -o "$WORK/relay" ./cmd/relay && go build -o "$WORK/relay-agent" ./cmd/relay-agent)

start_relay() {
  RELAY_TENANT=demo RELAY_DEMO=true RELAY_DEMO_USER=demo RELAY_DEMO_PASSWORD=demo RELAY_JWT_SECRET=edge-test RELAY_STORAGE=memory \
    RELAY_ADDR="127.0.0.1:$RP" "$WORK/relay" >"$WORK/relay.log" 2>&1 &
  RELAY_PID=$!
  for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$RP/healthz" >/dev/null && return 0; sleep 0.25; done
  fail "relay did not start"
}
start_agent() {
  AGENT_UPSTREAM="http://127.0.0.1:$RP" AGENT_API_KEY="$KEY" AGENT_LISTEN="127.0.0.1:$AP" AGENT_SPOOL_DIR="$WORK/spool" \
    AGENT_FORWARD_TIMEOUT=2s "$WORK/relay-agent" >>"$WORK/agent.log" 2>&1 &
  AGENT_PID=$!
  for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$AP/healthz" >/dev/null && return 0; sleep 0.25; done
  fail "agent did not start"
}

echo "== start the central relay and mint the agent's API key =="
start_relay
TOKEN=$(curl -fsS -X POST "http://127.0.0.1:$RP/v1/auth/login" -H 'content-type: application/json' -d '{"username":"demo","password":"demo"}' | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])')
KEY=$(curl -fsS -X POST "http://127.0.0.1:$RP/v1/api-keys" -H "Authorization: Bearer $TOKEN" -H 'content-type: application/json' -d '{"name":"edge-agent","role":"operator"}' | python3 -c 'import json,sys; print(json.load(sys.stdin)["key"])')
start_agent

send() { # key
  curl -sS -o /dev/null -w '%{http_code}' -X POST "http://127.0.0.1:$AP/v1/events" -H 'content-type: application/json' \
    -d "{\"type\":\"edge.test\",\"severity\":\"info\",\"idempotency_key\":\"$1\",\"data\":{\"id\":\"$1\"}}"
}
pending() { curl -fsS "http://127.0.0.1:$AP/v1/spool" | python3 -c 'import json,sys; print(json.load(sys.stdin)["pending"])'; }
relay_keys() { curl -fsS "http://127.0.0.1:$RP/v1/events/export?type=edge.test&limit=5000" -H "Authorization: Bearer $TOKEN" | python3 -c '
import json,sys
print("\n".join(json.loads(l)["idempotency_key"] for l in sys.stdin if l.strip()))'; }
wait_for() { # description command...
  local what="$1"; shift
  for _ in $(seq 1 360); do "$@" && return 0; sleep 0.5; done  # up to 3 minutes: the agent may be mid-backoff (30s cap)
  fail "timed out waiting for: $what"
}

echo "== 1. link up: events flow through the agent =="
for i in $(seq 1 5); do [[ "$(send "online-$i")" == 202 ]] || fail "agent refused online-$i"; done
wait_for "5 events at the relay" bash -c "[[ \$(curl -fsS 'http://127.0.0.1:$RP/v1/events/export?type=edge.test&limit=5000' -H 'Authorization: Bearer $TOKEN' | grep -c idempotency_key) == 5 ]]"
wait_for "empty spool" bash -c "[[ \$(curl -fsS http://127.0.0.1:$AP/v1/spool | python3 -c 'import json,sys; print(json.load(sys.stdin)[\"pending\"])') == 0 ]]"
echo "   5 delivered, spool empty"

echo "== 2. outage: the relay freezes; devices keep sending =="
kill -STOP "$RELAY_PID"
for i in $(seq 1 20); do [[ "$(send "outage-$i")" == 202 ]] || fail "the agent must accept events while the relay is down (outage-$i)"; done
[[ "$(send outage-1)" == 200 ]] || fail "a repeated key must be recognised as a duplicate"
sleep 6   # let several forward attempts time out against the frozen relay
[[ "$(pending)" == 20 ]] || fail "expected 20 pending during the outage, got $(pending)"
echo "   20 accepted and spooled while the relay was unreachable"

echo "== 3. the agent is killed (power loss) and restarted, still offline =="
kill -9 "$AGENT_PID"; wait "$AGENT_PID" 2>/dev/null || true
start_agent
[[ "$(pending)" == 20 ]] || fail "the restarted agent lost spooled events: pending=$(pending)"
echo "   all 20 survived the restart"

echo "== 4. the relay comes back =="
kill -CONT "$RELAY_PID"
wait_for "the spool to drain" bash -c "[[ \$(curl -fsS http://127.0.0.1:$AP/v1/spool | python3 -c 'import json,sys; print(json.load(sys.stdin)[\"pending\"])') == 0 ]]"
KEYS=$(relay_keys)
TOTAL=$(printf '%s\n' "$KEYS" | grep -c .)
UNIQUE=$(printf '%s\n' "$KEYS" | sort -u | grep -c .)
[[ "$TOTAL" == 25 && "$UNIQUE" == 25 ]] || fail "the relay holds $TOTAL events ($UNIQUE distinct keys); want exactly 25"
for i in $(seq 1 20); do printf '%s\n' "$KEYS" | grep -qx "outage-$i" || fail "outage-$i never arrived"; done
curl -fsS "http://127.0.0.1:$AP/v1/spool" | python3 -c '
import json,sys
s=json.load(sys.stdin)
assert s["rejected"]==0 and s["expired"]==0 and s["corrupt"]==0, s
assert s["upstream_reachable"] is True, s
print("   25 events at the relay, none lost, none duplicated; agent reports", s["forwarded"], "forwarded,", s["failures"], "failed attempts along the way")'

echo "PASS: edge spool"
