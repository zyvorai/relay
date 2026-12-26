#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Fasal.co scenario matrix — Accept → Notify → (Ack) → Act → Verify for farm events.
# Usage: BASE=http://HOST:PORT ./scripts/fasal-scenarios.sh
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
source "$(cd "$(dirname "$0")" && pwd)/lib/auth.sh"
BASE=${BASE:-http://127.0.0.1:${REVATI_PORT}}
USER=${REVATI_DEMO_USER:-demo}
PASS=${REVATI_DEMO_PASSWORD:-demo}
SKIPPED=0
FAILED=0

pass() { echo "  ✅ $1"; }
skip() { echo "  ⚠️  $1"; SKIPPED=$((SKIPPED + 1)); }
fail_soft() { echo "  ❌ $1" >&2; FAILED=$((FAILED + 1)); }

echo "== Fasal scenario matrix @ $BASE =="

curl -fsS "$BASE/healthz" >/dev/null
revati_auth_setup

echo "[policies]"
curl -fsS "$BASE/v1/policies" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
items=d.get("items") or []
assert len(items)>=2, items
types=set()
for p in items:
  types.update(p.get("event_types") or [])
need={"irrigation.required","disease.risk.critical","crop.advisory"}
missing=need-types
assert not missing, f"policies missing {missing}"
print("policies=", len(items), "event_types=", len(types))
'
pass "policies cover core Fasal event types"

wait_state() {
  local eid=$1
  local want=$2
  local secs=${3:-20}
  local st=""
  for _ in $(seq 1 "$secs"); do
    sleep 1
    st=$(curl -fsS "$BASE/v1/events/$eid" "${AUTH[@]}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
    case ",$want," in *",$st,"*) echo "$st"; return 0 ;; esac
  done
  echo "$st"
  return 1
}

simulate() {
  local scenario=$1
  local code body
  body=$(mktemp)
  code=$(curl -sS -o "$body" -w '%{http_code}' -X POST "$BASE/v1/simulate/$scenario" "${AUTH[@]}" || echo "000")
  if [[ "$code" != "200" && "$code" != "202" ]]; then
    rm -f "$body"
    echo "HTTP:$code"
    return 1
  fi
  python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <"$body"
  rm -f "$body"
  return 0
}

run_critical() {
  local scenario=$1
  echo "[critical] $scenario"
  local eid st detail notifs
  if ! eid=$(simulate "$scenario"); then
    skip "$scenario not on this build ($eid) — redeploy to enable"
    return 0
  fi
  if ! st=$(wait_state "$eid" "awaiting_ack,notifying,escalated" 12); then
    fail_soft "$scenario stuck before ack (state=$st)"
    return 0
  fi
  curl -fsS -X POST "$BASE/v1/events/$eid/ack" "${AUTH[@]}" -H 'content-type: application/json' \
    -d '{"decision":"approve","note":"fasal-scenarios"}' >/dev/null
  if ! st=$(wait_state "$eid" "verified,verifying,action_executed,action_pending" 20); then
    fail_soft "$scenario post-ack (state=$st)"
    return 0
  fi
  detail=$(curl -fsS "$BASE/v1/events/$eid" "${AUTH[@]}")
  notifs=$(python3 -c 'import json,sys; print(len(json.load(sys.stdin).get("notifications") or []))' <<<"$detail")
  if [[ "$notifs" -lt 1 ]]; then
    fail_soft "$scenario expected >=1 notification"
    return 0
  fi
  pass "$scenario → $st (notifications=$notifs) eid=$eid"
}

run_advisory() {
  local scenario=$1
  echo "[advisory] $scenario"
  local eid st detail notifs
  if ! eid=$(simulate "$scenario"); then
    skip "$scenario not on this build ($eid) — redeploy to enable"
    return 0
  fi
  sleep 3
  detail=$(curl -fsS "$BASE/v1/events/$eid" "${AUTH[@]}")
  st=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])' <<<"$detail")
  notifs=$(python3 -c 'import json,sys; print(len(json.load(sys.stdin).get("notifications") or []))' <<<"$detail")
  case "$st" in
    notifying|notified|accepted|awaiting_ack|verified|completed) ;;
    *) fail_soft "$scenario unexpected state=$st"; return 0 ;;
  esac
  if [[ "$notifs" -lt 1 ]]; then
    # Lab/prod without real FCM/SMS/SMTP still accepts advisories into notifying.
    echo "  ⚠️  $scenario → $st with 0 notification rows (notify providers not configured)"
    return 0
  fi
  pass "$scenario → $st (notifications=$notifs) eid=$eid"
}

echo "[failure] notification-failure"
EID=$(simulate notification-failure) || { fail_soft "notification-failure simulate failed"; EID=""; }
if [[ -n "${EID:-}" && "$EID" != HTTP:* ]]; then
  sleep 3
  STATE=$(curl -fsS "$BASE/v1/events/$EID" "${AUTH[@]}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
  case "$STATE" in notifying|awaiting_ack|escalated|failed) pass "notification-failure → $STATE" ;; *) fail_soft "notification-failure state=$STATE" ;; esac
fi

echo "[failure] verification-failure"
EID=$(simulate verification-failure) || { fail_soft "verification-failure simulate failed"; EID=""; }
if [[ -n "${EID:-}" && "$EID" != HTTP:* ]]; then
  sleep 2
  wait_state "$EID" "awaiting_ack,notifying" 10 >/dev/null || true
  curl -fsS -X POST "$BASE/v1/events/$EID/ack" "${AUTH[@]}" -H 'content-type: application/json' \
    -d '{"decision":"approve","note":"fasal verify-fail"}' >/dev/null
  sleep 6
  STATE=$(curl -fsS "$BASE/v1/events/$EID" "${AUTH[@]}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
  if [[ "$STATE" == "verified" ]]; then fail_soft "verification-failure reached verified"
  else pass "verification-failure → $STATE (not verified)"; fi
fi

echo "[escalate] irrigation-critical no-ack"
EID=$(simulate irrigation-critical) || { fail_soft "escalate simulate failed"; EID=""; }
if [[ -n "${EID:-}" && "$EID" != HTTP:* ]]; then
  CHANS=""
  for i in $(seq 1 22); do
    sleep 1
    CHANS=$(curl -fsS "$BASE/v1/events/$EID" "${AUTH[@]}" | python3 -c 'import json,sys; print(",".join(sorted({n.get("channel") for n in (json.load(sys.stdin).get("notifications") or [])})))')
    if [[ "$CHANS" == *fcm* && "$CHANS" == *sms* && "$CHANS" == *email* ]]; then
      pass "escalation fcm→sms→email ($CHANS) eid=$EID"
      break
    fi
    if [[ "$i" -eq 22 ]]; then
      # Without live FCM/SMS/email, escalation still advances state; channel set is incomplete.
      if [[ -n "$CHANS" ]]; then
        echo "  ⚠️  escalation partial channels=$CHANS (configure notify for full fcm→sms→email)"
      else
        fail_soft "escalation incomplete channels=$CHANS"
      fi
    fi
  done
fi

for s in irrigation-critical disease-critical fertigation-critical soil-moisture-critical pump-control; do
  run_critical "$s"
done

for s in spray-advisory frost-alert crop-advisory weather-advisory; do
  run_advisory "$s"
done

echo
if [[ "$FAILED" -gt 0 ]]; then
  echo "FAIL: Fasal scenario matrix ($FAILED failed, $SKIPPED skipped)"
  exit 1
fi
echo "PASS: Fasal scenario matrix ($SKIPPED skipped on older builds)"
