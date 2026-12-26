#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Decision backend matrix — native (Revati-only) and optional Forge Decision Records.
# Usage:
#   BASE=http://HOST:PORT ./scripts/decision-backend-scenarios.sh
# Forge path (optional):
#   FORGE_BASE=http://HOST:30631 FORGE_API_KEY=… ./scripts/decision-backend-scenarios.sh
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
BASE=${BASE:-http://127.0.0.1:${REVATI_PORT}}
FORGE_BASE=${FORGE_BASE:-${REVATI_FORGE_BASE_URL:-}}
FORGE_API_KEY=${FORGE_API_KEY:-${REVATI_FORGE_API_KEY:-}}
USER=${REVATI_DEMO_USER:-demo}
PASS=${REVATI_DEMO_PASSWORD:-demo}
FAILED=0
SKIPPED=0

pass() { echo "  ✅ $1"; }
skip() { echo "  ⚠️  $1"; SKIPPED=$((SKIPPED + 1)); }
fail() { echo "  ❌ $1" >&2; FAILED=$((FAILED + 1)); }

echo "== Decision backend scenarios @ $BASE =="
curl -fsS "$BASE/healthz" >/dev/null
LOGIN=$(curl -fsS -X POST "$BASE/v1/auth/login" -H 'content-type: application/json' \
  -d "{\"username\":\"$USER\",\"password\":\"$PASS\"}")
TOKEN=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])' <<<"$LOGIN")
AUTH=(-H "Authorization: Bearer $TOKEN" -H 'content-type: application/json')

wait_state() {
  local eid=$1 want=$2 secs=${3:-25} st=""
  for _ in $(seq 1 "$secs"); do
    sleep 1
    st=$(curl -fsS "$BASE/v1/events/$eid" -H "Authorization: Bearer $TOKEN" \
      | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
    case ",$want," in *",$st,"*) echo "$st"; return 0 ;; esac
  done
  echo "$st"
  return 1
}

put_policy() {
  local backend=$1
  local body
  body=$(python3 - <<PY
import json, time
now = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
print(json.dumps({
  "id": "pol_decision_backend_test",
  "tenant_id": "fasal-demo",
  "name": "Decision backend test ($backend)",
  "description": "Ephemeral policy for decision-backend-scenarios.sh",
  "event_types": ["decision.backend.test"],
  "severities": ["critical"],
  "initial_channels": ["fcm"],
  "ack_required": True,
  "ack_timeout_seconds": 120,
  "escalations": [],
  "require_approval": True,
  "decision_backend": "$backend",
  "verify_action": True,
  "verification_ttl_seconds": 60,
  "max_attempts": 5,
  "enabled": True,
  "labels": {"suite": "decision-backend"},
  "created_at": now,
  "updated_at": now,
}))
PY
)
  curl -fsS -X PUT "$BASE/v1/policies/pol_decision_backend_test" "${AUTH[@]}" -d "$body" >/dev/null
}

accept_event() {
  local key=$1
  local body
  body=$(python3 - <<PY
import json, time
print(json.dumps({
  "type": "decision.backend.test",
  "source": "decision-backend-scenarios",
  "severity": "critical",
  "idempotency_key": "$key",
  "data": {
    "recipient": "demo-device-token",
    "fcm_recipient": "demo-device-token",
    "recommended_action": {
      "target": "farm-controller",
      "command": "irrigation.start",
      "payload": {"zone": "TEST", "duration_minutes": 1}
    },
    "verification_delay_seconds": 2
  },
  "occurred_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
}))
PY
)
  curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -d "$body" \
    | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])'
}

echo "[native] approve → act → verify"
put_policy native
EID=$(accept_event "decision-native-$(date +%s)")
if ! st=$(wait_state "$EID" "awaiting_ack,notifying,escalated" 15); then
  fail "native stuck before ack (state=$st)"
else
  curl -fsS -X POST "$BASE/v1/events/$EID/ack" "${AUTH[@]}" \
    -d '{"decision":"approve","note":"native-path"}' >/dev/null
  if ! st=$(wait_state "$EID" "verified,verifying,action_executed,action_pending" 25); then
    fail "native post-approve (state=$st)"
  else
    pass "native → $st eid=$EID"
  fi
fi

echo "[forge] approve → Decision Record → human freeze → act"
if [[ -z "${FORGE_BASE}" || -z "${FORGE_API_KEY}" ]]; then
  skip "forge path skipped (set FORGE_BASE + FORGE_API_KEY)"
else
  # Probe Forge before mutating Revati policy
  if ! curl -fsS -m 8 -X POST "$FORGE_BASE/api/zeus/decisions" \
      -H "Authorization: Bearer $FORGE_API_KEY" -H 'content-type: application/json' \
      -d "{\"agent\":\"zyvor-revati\",\"origin\":\"Investigation\",\"summary\":\"probe\",\"recommendationText\":\"noop\",\"evidence\":[{\"kind\":\"probe\"}],\"clientRequestId\":\"revati/probe/$(date +%s)\"}" \
      >/tmp/forge-probe.json 2>/tmp/forge-probe.err; then
    skip "forge unreachable ($(head -c 120 /tmp/forge-probe.err))"
  else
    put_policy forge
    EID=$(accept_event "decision-forge-$(date +%s)")
    if ! st=$(wait_state "$EID" "awaiting_ack,notifying,escalated" 15); then
      fail "forge path stuck before ack (state=$st)"
    else
      code=$(curl -sS -o /tmp/ack-forge.json -w '%{http_code}' -X POST "$BASE/v1/events/$EID/ack" "${AUTH[@]}" \
        -d '{"decision":"approve","note":"forge-path"}' || echo 000)
      if [[ "$code" != "200" && "$code" != "201" ]]; then
        fail "forge approve HTTP $code $(head -c 200 /tmp/ack-forge.json)"
      elif ! st=$(wait_state "$EID" "awaiting_decision" 12); then
        fail "expected awaiting_decision after approve (state=$st) — is REVATI_FORGE_BASE_URL set on Revati?"
      else
        DR=$(curl -fsS "$BASE/v1/events/$EID" -H "Authorization: Bearer $TOKEN" \
          | python3 -c 'import json,sys; e=json.load(sys.stdin)["event"]; print(e.get("forge_decision_record_id") or (e.get("tags") or {}).get("forge_decision_record_id",""))')
        if [[ -z "$DR" ]]; then
          fail "missing forge_decision_record_id on event $EID"
        else
          pass "forge Decision Record opened id=$DR"
          # Human research step — freeze Approved via Forge
          if ! curl -fsS -m 15 -X POST "$FORGE_BASE/api/zeus/decisions/$DR/freeze" \
              -H "Authorization: Bearer $FORGE_API_KEY" -H 'content-type: application/json' \
              -d '{"rationale":"decision-backend-scenarios human approve","decision":"Approved"}' >/dev/null; then
            fail "forge freeze failed for $DR"
          else
            if ! st=$(wait_state "$EID" "verified,verifying,action_executed,action_pending" 30); then
              fail "forge post-freeze (state=$st)"
            else
              pass "forge Approved → $st eid=$EID"
            fi
          fi
        fi
      fi
    fi

    echo "[forge] Rejected freeze → failed (no act)"
    put_policy forge
    EID=$(accept_event "decision-forge-rej-$(date +%s)")
    wait_state "$EID" "awaiting_ack,notifying,escalated" 15 >/dev/null || true
    curl -fsS -X POST "$BASE/v1/events/$EID/ack" "${AUTH[@]}" \
      -d '{"decision":"approve","note":"forge-reject-path"}' >/dev/null || true
    if ! st=$(wait_state "$EID" "awaiting_decision" 12); then
      fail "reject-path expected awaiting_decision (state=$st)"
    else
      DR=$(curl -fsS "$BASE/v1/events/$EID" -H "Authorization: Bearer $TOKEN" \
        | python3 -c 'import json,sys; e=json.load(sys.stdin)["event"]; print(e.get("forge_decision_record_id") or (e.get("tags") or {}).get("forge_decision_record_id",""))')
      curl -fsS -m 15 -X POST "$FORGE_BASE/api/zeus/decisions/$DR/freeze" \
        -H "Authorization: Bearer $FORGE_API_KEY" -H 'content-type: application/json' \
        -d '{"rationale":"decision-backend-scenarios human reject","decision":"Rejected"}' >/dev/null
      if ! st=$(wait_state "$EID" "failed" 20); then
        fail "reject-path expected failed (state=$st)"
      else
        pass "forge Rejected → failed eid=$EID"
      fi
    fi
  fi
fi

# Restore default critical farm policy backend to native for other suites
curl -fsS "$BASE/v1/policies" -H "Authorization: Bearer $TOKEN" >/tmp/pols.json || true
python3 - <<'PY' >/tmp/restore-critical.json || true
import json
d=json.load(open("/tmp/pols.json"))
for p in d.get("items") or []:
  if p.get("id")=="pol_critical_farm":
    p["decision_backend"]="native"
    p["updated_at"]=__import__("time").strftime("%Y-%m-%dT%H:%M:%SZ", __import__("time").gmtime())
    print(json.dumps(p))
    break
PY
if [[ -s /tmp/restore-critical.json ]]; then
  curl -fsS -X PUT "$BASE/v1/policies/pol_critical_farm" "${AUTH[@]}" -d @/tmp/restore-critical.json >/dev/null || true
fi

echo ""
echo "decision-backend: failed=$FAILED skipped=$SKIPPED"
[[ "$FAILED" -eq 0 ]]
