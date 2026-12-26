#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# UX / API contract matrix — covers console surfaces against a live Revati.
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
source "$(cd "$(dirname "$0")" && pwd)/lib/auth.sh"
BASE=${BASE:-http://127.0.0.1:${REVATI_PORT}}
USER=${REVATI_DEMO_USER:-demo}
PASS=${REVATI_DEMO_PASSWORD:-demo}

echo "== UX API matrix =="
echo "[healthz]"
curl -fsS "$BASE/healthz" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("status")=="ok", d'

echo "[readyz]"
curl -fsS "$BASE/readyz" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("status") in ("ready","ok"), d'

echo "[oidc config shape]"
curl -fsS "$BASE/v1/auth/oidc/config" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert "enabled" in d, d'

echo "[login]"
revati_auth_setup

echo "[dashboard fields]"
curl -fsS "$BASE/v1/dashboard" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
for k in ("accepted_events","awaiting_ack","verified_actions","dlq","duplicate_suppressed","escalated"):
  assert k in d, f"missing {k}: {d.keys()}"
assert isinstance(d.get("providers",[]), list)
print("dashboard ok")
'

echo "[events list]"
curl -fsS "$BASE/v1/events?limit=50" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
assert "items" in d and isinstance(d["items"], list)
print("events=", len(d["items"]))
'

echo "[policies]"
curl -fsS "$BASE/v1/policies" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
assert "items" in d and len(d["items"])>=1
p=d["items"][0]
for k in ("id","name","enabled"):
  assert k in p, p
print("policies=", len(d["items"]))
'

echo "[providers]"
curl -fsS "$BASE/v1/providers" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
assert "items" in d and isinstance(d["items"], list)
print("providers=", len(d["items"]))
'

echo "[manual intake + duplicate]"
KEY="ux-intake-$(date +%s)-$$"
BODY="{\"type\":\"crop.advisory\",\"source\":\"ux-matrix\",\"severity\":\"info\",\"idempotency_key\":\"$KEY\",\"data\":{\"recipient\":\"demo-device-token\"}}"
A=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "$BODY")
B=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "$BODY")
python3 -c '
import json,sys
a=json.loads(sys.argv[1]); b=json.loads(sys.argv[2])
assert a.get("created") is True or a.get("duplicate") is False
assert b.get("duplicate") is True
assert a["event"]["id"]==b["event"]["id"]
print("intake+dup ok", a["event"]["id"])
' "$A" "$B"

echo "[event detail shape]"
EID=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$A")
curl -fsS "$BASE/v1/events/$EID" "${AUTH[@]}" | python3 -c '
import json,sys
d=json.load(sys.stdin)
for k in ("event","timeline","notifications","actions","verifications"):
  assert k in d, f"missing {k}"
assert d["event"]["id"]
print("detail ok")
'

echo "[reject ack → failed]"
SIM=$(curl -fsS -X POST "$BASE/v1/simulate/irrigation-critical" "${AUTH[@]}")
RID=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$SIM")
# wait until ackable
for _ in $(seq 1 20); do
  ST=$(curl -fsS "$BASE/v1/events/$RID" "${AUTH[@]}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
  case "$ST" in awaiting_ack|notifying|accepted) break ;; esac
  sleep 0.5
done
curl -fsS -X POST "$BASE/v1/events/$RID/ack" "${AUTH[@]}" -H 'content-type: application/json' \
  -d '{"decision":"reject","note":"ux-matrix reject"}' >/dev/null
RST=""
for _ in $(seq 1 20); do
  RST=$(curl -fsS "$BASE/v1/events/$RID" "${AUTH[@]}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])')
  [[ "$RST" == "failed" ]] && break
  sleep 0.5
done
[[ "$RST" == "failed" ]] || { echo "expected failed after reject, got $RST" >&2; exit 1; }
echo "reject → failed ok"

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

echo "[simulate disease opens verified path]"
SIM=$(curl -fsS -X POST "$BASE/v1/simulate/disease-critical" "${AUTH[@]}")
DID=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$SIM")
wait_state "$DID" "awaiting_ack,notifying,accepted,escalated" 15 >/dev/null || true
curl -fsS -X POST "$BASE/v1/events/$DID/ack" "${AUTH[@]}" -H 'content-type: application/json' \
  -d '{"decision":"approve","note":"ux"}' >/dev/null
if ! DST=$(wait_state "$DID" "verified,verifying,action_executed,action_pending,acknowledged" 25); then
  echo "unexpected disease state: $DST" >&2; exit 1
fi
echo "disease state: $DST"

echo "[api keys: create, use, cannot manage keys, revoke]"
KEY_RESP=$(curl -fsS -X POST "$BASE/v1/api-keys" "${AUTH[@]}" -H 'content-type: application/json' \
  -d '{"name":"ux-matrix","role":"viewer","expires_in_days":1}')
KEY=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["key"])' <<<"$KEY_RESP")
KEY_ID=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["api_key"]["id"])' <<<"$KEY_RESP")
code() { curl -s -o /dev/null -w '%{http_code}' "$@"; }
[[ "$(code "$BASE/v1/events?limit=1" -H "Authorization: Bearer $KEY")" == 200 ]] || { echo "api key could not read events" >&2; exit 1; }
[[ "$(code -X POST "$BASE/v1/events" -H "Authorization: Bearer $KEY" -H 'content-type: application/json' -d '{"type":"x","idempotency_key":"ux-key"}')" == 403 ]] || { echo "viewer key must not write events" >&2; exit 1; }
[[ "$(code "$BASE/v1/api-keys" -H "Authorization: Bearer $KEY")" == 403 ]] || { echo "api key must not manage keys" >&2; exit 1; }
curl -fsS "$BASE/v1/api-keys" "${AUTH[@]}" | python3 -c '
import json,sys
raw=sys.stdin.read(); d=json.loads(raw)
assert any(k["name"]=="ux-matrix" for k in d["items"]), "created key not listed"
assert "secret" not in raw.lower(), "list must not expose secrets"
print("api keys listed:", len(d["items"]))
'
curl -fsS -X DELETE "$BASE/v1/api-keys/$KEY_ID" "${AUTH[@]}" >/dev/null
[[ "$(code "$BASE/v1/events?limit=1" -H "Authorization: Bearer $KEY")" == 401 ]] || { echo "revoked key must get 401" >&2; exit 1; }

echo "PASS: UX API matrix"
