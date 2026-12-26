#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
source "$(cd "$(dirname "$0")" && pwd)/lib/auth.sh"
BASE=${BASE:-http://127.0.0.1:${REVATI_PORT}}
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

echo "== reliability matrix =="

echo "[healthz] liveness without store dependency"
curl -fsS "$BASE/healthz" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["status"]=="ok", d'

echo "[readyz] readiness includes store"
curl -fsS "$BASE/readyz" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["status"] in ("ready","ok"), d'

echo "[idempotency x100]"
USER=${REVATI_DEMO_USER:-demo}
PASS=${REVATI_DEMO_PASSWORD:-demo}
revati_auth_setup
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
# Verification never succeeds (the scenario withholds it); after its attempts run out Revati must roll back.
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

echo "[unverified outcome past its deadline rolls back]"
DL_TYPE="matrix.deadline.$(date +%s)"
curl -fsS -X PUT "$BASE/v1/policies/matrix-deadline" "${AUTH[@]}" -H 'content-type: application/json' -d "{
  \"name\":\"matrix deadline\",\"event_types\":[\"$DL_TYPE\"],\"severities\":[],\"initial_channels\":[\"fcm\"],
  \"ack_required\":true,\"ack_timeout_seconds\":120,\"max_attempts\":3,\"enabled\":true,
  \"require_approval\":true,\"verify_action\":false,\"verify_deadline_seconds\":5,
  \"compensation\":{\"command\":\"matrix.undo\"}}" >/dev/null
DL_RESP=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "{
  \"type\":\"$DL_TYPE\",\"severity\":\"critical\",\"idempotency_key\":\"$DL_TYPE\",
  \"data\":{\"recipient\":\"matrix\",\"recommended_action\":{\"target\":\"farm-controller\",\"command\":\"matrix.do\"}}}")
DL_EVENT=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$DL_RESP")
wait_state "$DL_EVENT" "awaiting_ack" 20 >/dev/null || { echo "deadline event never reached awaiting_ack" >&2; exit 1; }
echo "[dry-run previews the action without acting]"
ACT_BEFORE=$(curl -fsS "$BASE/v1/actions?limit=500" "${AUTH[@]}" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["items"]))')
curl -fsS -X POST "$BASE/v1/events/$DL_EVENT/dry-run" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
assert d["action"]["command"]=="matrix.do" and d["action"]["source"]=="recommended_action", d["action"]
assert d["rollback"]["available"] and d["rollback"]["command"]=="matrix.undo", d["rollback"]
assert d["approval"]["required"], d["approval"]
assert d["verification"]["deadline_seconds"]==5, d["verification"]
assert d["gateway"]["supported"], d["gateway"]
print("preview ok:", d["gateway"]["summary"])
'
ACT_AFTER=$(curl -fsS "$BASE/v1/actions?limit=500" "${AUTH[@]}" | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["items"]))')
[[ "$ACT_BEFORE" == "$ACT_AFTER" ]] || { echo "dry-run created an action ($ACT_BEFORE -> $ACT_AFTER)" >&2; exit 1; }
curl -fsS -X POST "$BASE/v1/events/$DL_EVENT/ack" "${AUTH[@]}" -H 'content-type: application/json' -d '{"decision":"approve","note":"deadline matrix"}' >/dev/null
# Nobody verifies; the deadline (5s after the action runs) must turn that into a rollback.
if ! DL_STATE=$(wait_state "$DL_EVENT" "compensated" 60); then
  echo "expected compensated after the verification deadline, got $DL_STATE" >&2; exit 1
fi
curl -fsS "$BASE/v1/events/$DL_EVENT" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
vs=d["verifications"]
assert len(vs)==1 and vs[0]["state"]=="failed" and vs[0]["verifier"]=="revati-deadline", vs
assert vs[0]["evidence"]["state_at_deadline"]=="action_executed", ("the action should have run before the deadline fired", vs[0]["evidence"])
print("deadline verdict recorded:", vs[0]["evidence"])
'
curl -fsS -X DELETE "$BASE/v1/policies/matrix-deadline" "${AUTH[@]}" >/dev/null

echo "[dual approval needs two different people; the action cannot be forced by hand]"
DU_TYPE="matrix.dual.$(date +%s)"
curl -fsS -X PUT "$BASE/v1/policies/matrix-dual" "${AUTH[@]}" -H 'content-type: application/json' -d "{
  \"name\":\"matrix dual\",\"event_types\":[\"$DU_TYPE\"],\"severities\":[],\"initial_channels\":[\"fcm\"],\"ack_required\":true,
  \"ack_timeout_seconds\":120,\"max_attempts\":3,\"enabled\":true,\"approval\":\"dual\"}" >/dev/null
DU_EVENT=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "{
  \"type\":\"$DU_TYPE\",\"severity\":\"critical\",\"idempotency_key\":\"$DU_TYPE\",
  \"data\":{\"recipient\":\"matrix\",\"recommended_action\":{\"target\":\"farm-controller\",\"command\":\"matrix.dual\"}}}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])')
wait_state "$DU_EVENT" "awaiting_ack" 20 >/dev/null || { echo "dual event never reached awaiting_ack" >&2; exit 1; }
count_actions() { curl -fsS "$BASE/v1/actions?limit=500" "${AUTH[@]}" | python3 -c 'import json,sys; print(len([a for a in json.load(sys.stdin)["items"] if a["event_id"]==sys.argv[1]]))' "$DU_EVENT"; }
curl -fsS -X POST "$BASE/v1/events/$DU_EVENT/ack" "${AUTH[@]}" -H 'content-type: application/json' -d '{"decision":"approve"}' >/dev/null
[[ "$(count_actions)" == 0 ]] || { echo "one approval ran a dual-approval action" >&2; exit 1; }
curl -fsS -X POST "$BASE/v1/events/$DU_EVENT/ack" "${AUTH[@]}" -H 'content-type: application/json' -d '{"decision":"approve"}' >/dev/null  # same person again
[[ "$(count_actions)" == 0 ]] || { echo "the same person approving twice unlocked a dual action" >&2; exit 1; }
FORCE=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/v1/events/$DU_EVENT/actions" "${AUTH[@]}")
[[ "$FORCE" == 409 ]] || { echo "manual execution skipped dual approval (HTTP $FORCE)" >&2; exit 1; }
KEY2=$(curl -fsS -X POST "$BASE/v1/api-keys" "${AUTH[@]}" -H 'content-type: application/json' -d '{"name":"matrix-second-approver","role":"operator"}' | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d["key"]+" "+d["api_key"]["id"])')
KEY2_ID=${KEY2##* }; KEY2=${KEY2%% *}
curl -fsS -X POST "$BASE/v1/events/$DU_EVENT/ack" -H "Authorization: Bearer $KEY2" -H 'content-type: application/json' -d '{"decision":"approve"}' >/dev/null
[[ "$(count_actions)" == 1 ]] || { echo "the second approver should have created exactly one action" >&2; exit 1; }
curl -fsS -X DELETE "$BASE/v1/api-keys/$KEY2_ID" "${AUTH[@]}" >/dev/null
curl -fsS -X DELETE "$BASE/v1/policies/matrix-dual" "${AUTH[@]}" >/dev/null

echo "[auto approval runs low-risk actions, and is refused for critical]"
AU_TYPE="matrix.auto.$(date +%s)"
CODE=$(curl -s -o /dev/null -w '%{http_code}' -X PUT "$BASE/v1/policies/matrix-auto" "${AUTH[@]}" -H 'content-type: application/json' -d "{
  \"name\":\"matrix auto\",\"event_types\":[\"$AU_TYPE\"],\"severities\":[\"critical\"],\"initial_channels\":[\"fcm\"],\"approval\":\"auto\",\"enabled\":true}")
[[ "$CODE" == 400 ]] || { echo "auto approval for critical events must be refused (got HTTP $CODE)" >&2; exit 1; }
curl -fsS -X PUT "$BASE/v1/policies/matrix-auto" "${AUTH[@]}" -H 'content-type: application/json' -d "{
  \"name\":\"matrix auto\",\"event_types\":[\"$AU_TYPE\"],\"severities\":[\"info\"],\"initial_channels\":[\"fcm\"],\"ack_required\":false,
  \"max_attempts\":3,\"enabled\":true,\"approval\":\"auto\"}" >/dev/null
AU_EVENT=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "{
  \"type\":\"$AU_TYPE\",\"severity\":\"info\",\"idempotency_key\":\"$AU_TYPE\",
  \"data\":{\"recipient\":\"matrix\",\"recommended_action\":{\"target\":\"farm-controller\",\"command\":\"matrix.auto\"}}}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])')
# No person acts; the action must still run, and the record must say nobody approved it.
for _ in $(seq 1 40); do
  if curl -fsS "$BASE/v1/events/$AU_EVENT" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
ok=any(a["state"]=="executed" for a in d["actions"]) and [x["actor"] for x in d["approvals"]]==["policy:auto"]
sys.exit(0 if ok else 1)'; then AU_OK=1; break; fi
  sleep 1
done
[[ "${AU_OK:-0}" == 1 ]] || { echo "auto-approved action did not execute with a policy:auto approval" >&2; exit 1; }
curl -fsS -X DELETE "$BASE/v1/policies/matrix-auto" "${AUTH[@]}" >/dev/null

echo "[control loop smoke]"
"$ROOT/scripts/smoke.sh"

echo "PASS: reliability matrix"
