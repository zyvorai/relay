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

echo "[control loop smoke]"
"$ROOT/scripts/smoke.sh"

echo "PASS: reliability matrix"
