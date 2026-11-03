#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
source "$(cd "$(dirname "$0")" && pwd)/lib/auth.sh"
BASE=${BASE:-http://127.0.0.1:${RELAY_PORT}}
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

echo "== reliability matrix =="

echo "[healthz] liveness without store dependency"
curl -fsS "$BASE/healthz" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["status"]=="ok", d'

echo "[readyz] readiness includes store"
curl -fsS "$BASE/readyz" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["status"] in ("ready","ok"), d'

echo "[idempotency x100]"
USER=${RELAY_DEMO_USER:-demo}
PASS=${RELAY_DEMO_PASSWORD:-demo}
relay_auth_setup
KEY="matrix-idem-$(date +%s)"
BODY="{\"type\":\"crop.advisory\",\"source\":\"matrix\",\"severity\":\"info\",\"idempotency_key\":\"$KEY\",\"data\":{\"recipient\":\"demo-device-token\"}}"
FIRST=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "$BODY")
EVENT_ID=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$FIRST")
for i in $(seq 1 100); do
  RESP=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "$BODY")
  DUP=$(python3 -c 'import json,sys; print(str(json.load(sys.stdin)["duplicate"]).lower())' <<<"$RESP")
  ID=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$RESP")
  [[ "$DUP" == "true" ]] || { echo "expected duplicate on retry $i" >&2; exit 1; }
  [[ "$ID" == "$EVENT_ID" ]] || { echo "event id drift on retry $i" >&2; exit 1; }
done

echo "[verification failure scenario]"
SIM=$(curl -fsS -X POST "$BASE/v1/simulate/verification-failure" "${AUTH[@]}")
VF_EVENT=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$SIM")
sleep 2
curl -fsS -X POST "$BASE/v1/events/$VF_EVENT/ack" "${AUTH[@]}" -H 'content-type: application/json' -d '{"decision":"approve","note":"matrix"}' >/dev/null
sleep 6
STATE=$(curl -fsS "$BASE/v1/events/$VF_EVENT" "${AUTH[@]}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
[[ "$STATE" != "verified" ]] || { echo "verification-failure reached verified" >&2; exit 1; }

echo "[notification failure scenario creates retry path]"
SIM=$(curl -fsS -X POST "$BASE/v1/simulate/notification-failure" "${AUTH[@]}")
FCM_EVENT=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$SIM")
# Live notify can leave the event in accepted briefly before the first channel attempt.
STATE=""
for _ in $(seq 1 20); do
  sleep 0.5
  STATE=$(curl -fsS "$BASE/v1/events/$FCM_EVENT" "${AUTH[@]}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
  case "$STATE" in notifying|awaiting_ack|escalated|failed) break ;; esac
done
case "$STATE" in
  notifying|awaiting_ack|escalated|failed) echo "notification failure state: $STATE" ;;
  *) echo "unexpected notification failure state: $STATE" >&2; exit 1 ;;
esac

wait_state() {
  local eid=$1 want=$2 secs=${3:-25}
  local st=""
  for _ in $(seq 1 "$secs"); do
    sleep 1
    st=$(curl -fsS "$BASE/v1/events/$eid" "${AUTH[@]}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
    case ",$want," in *",$st,"*) echo "$st"; return 0 ;; esac
  done
  echo "$st"
  return 1
}

echo "[disease-critical scenario]"
SIM=$(curl -fsS -X POST "$BASE/v1/simulate/disease-critical" "${AUTH[@]}")
DIS_EVENT=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$SIM")
wait_state "$DIS_EVENT" "awaiting_ack,notifying,accepted,escalated" 15 >/dev/null || true
curl -fsS -X POST "$BASE/v1/events/$DIS_EVENT/ack" "${AUTH[@]}" -H 'content-type: application/json' -d '{"decision":"approve","note":"disease matrix"}' >/dev/null
if ! DIS_STATE=$(wait_state "$DIS_EVENT" "verified,verifying,action_executed,action_pending" 25); then
  echo "unexpected disease-critical state: $DIS_STATE" >&2; exit 1
fi
echo "disease-critical state: $DIS_STATE"

echo "[failed verification rolls the action back, once]"
SIM=$(curl -fsS -X POST "$BASE/v1/simulate/verification-failure" "${AUTH[@]}")
RB_EVENT=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$SIM")
wait_state "$RB_EVENT" "awaiting_ack,notifying,accepted,escalated" 15 >/dev/null || true
curl -fsS -X POST "$BASE/v1/events/$RB_EVENT/ack" "${AUTH[@]}" -H 'content-type: application/json' -d '{"decision":"approve","note":"rollback matrix"}' >/dev/null
# Verification never succeeds (the scenario withholds it); after its attempts run out Relay must roll back.
if ! RB_STATE=$(wait_state "$RB_EVENT" "compensated" 90); then
  echo "expected compensated after failed verification, got $RB_STATE" >&2; exit 1
fi
curl -fsS "$BASE/v1/actions?limit=200" "${AUTH[@]}" | python3 -c '
import json,sys
ev=sys.argv[1]
acts=[a for a in json.load(sys.stdin)["items"] if a["event_id"]==ev]
fwd=[a for a in acts if not a.get("kind")]
rb=[a for a in acts if a.get("kind")=="compensation"]
assert len(fwd)==1 and fwd[0]["state"]=="executed", ("forward action", fwd)
assert len(rb)==1, ("want exactly one rollback", rb)
assert rb[0]["state"]=="executed" and rb[0]["compensates_action_id"]==fwd[0]["id"], rb[0]
assert rb[0]["idempotency_key"]=="comp/"+fwd[0]["id"], rb[0]
print("rollback", rb[0]["command"], "executed once, compensates", fwd[0]["id"])
' "$RB_EVENT"

echo "[control loop smoke]"
"$ROOT/scripts/smoke.sh"

echo "PASS: reliability matrix"
