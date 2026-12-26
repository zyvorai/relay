#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Fasal live demo driver: publish irrigation + disease via Pub/Sub REST,
# print console URL + event IDs, and emit SQL with live keys filled in.
#
# Usage:
#   BASE=https://<lab-host>:18080 \
#   GATEWAY=http://<lab-host>:18083 \
#   REVATI_TLS_INSECURE=1 \
#   ./scripts/fasal-live-demo.sh
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
# shellcheck source=lib/ports.sh
source "$ROOT/scripts/lib/ports.sh"

BASE="${BASE:-http://127.0.0.1:${REVATI_PORT}}"
GATEWAY="${GATEWAY:-http://127.0.0.1:18083}"
PROJECT="${PROJECT:-fasal-onprem}"
USER="${REVATI_DEMO_USER:-demo}"
PASS="${REVATI_DEMO_PASSWORD:-demo}"
CONSOLE_URL="${CONSOLE_URL:-$BASE}"
# When lab gateway auth is on: export GATEWAY_AUTH_TOKEN=$(cat /tmp/lab-gateway.token)
GW_AUTH=()
if [[ -n "${GATEWAY_AUTH_TOKEN:-}" ]]; then
  GW_AUTH=(-H "Authorization: Bearer ${GATEWAY_AUTH_TOKEN}")
elif [[ -f /tmp/lab-gateway.token ]]; then
  GW_AUTH=(-H "Authorization: Bearer $(tr -d '\n' </tmp/lab-gateway.token)")
fi

CURL=(curl -fsS)
if [[ "${REVATI_TLS_INSECURE:-}" == "1" || "$BASE" == https://* ]]; then
  CURL=(curl -kfsS)
fi

echo "== Fasal live demo =="
echo "  revati:    $BASE"
echo "  gateway:  $GATEWAY"
echo "  console:  $CONSOLE_URL"
echo

"${CURL[@]}" "$BASE/healthz" >/dev/null
"${CURL[@]}" "$GATEWAY/healthz" >/dev/null
echo "  health:   OK"

LOGIN=$("${CURL[@]}" -X POST "$BASE/v1/auth/login" \
  -H 'content-type: application/json' \
  -d "{\"username\":\"$USER\",\"password\":\"$PASS\"}")
TOKEN=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])' <<<"$LOGIN")
AUTH=(-H "Authorization: Bearer $TOKEN")

TS=$(date +%s)
IRR_KEY="fasal/demo/irrigation/$TS"
DIS_KEY="fasal/demo/disease/$TS"

publish() {
  local topic=$1 key=$2 severity=$3 data_json=$4
  local data
  data=$(printf '%s' "$data_json" | base64 | tr -d '\n')
  "${CURL[@]}" -X POST "$GATEWAY/v1/projects/$PROJECT/topics/${topic}:publish" \
    -H 'content-type: application/json' \
    "${GW_AUTH[@]}" \
    -d "{\"messages\":[{\"data\":\"$data\",\"attributes\":{\"severity\":\"$severity\",\"source\":\"fasal-live-demo\",\"idempotency_key\":\"$key\"}}]}" \
    >/dev/null
}

echo "  publish:  irrigation.required ($IRR_KEY)"
publish irrigation.required "$IRR_KEY" critical \
  '{"zone":"A4","farm":"demo-farm","recommended_action":{"target":"farm-controller","command":"irrigation.start","payload":{"zone":"A4","liters":18000}}}'

echo "  publish:  disease.risk.critical ($DIS_KEY)"
publish disease.risk.critical "$DIS_KEY" critical \
  '{"zone":"B2","crop":"tomato","recommended_action":{"target":"farm-controller","command":"inspection.create","payload":{"zone":"B2"}}}'

sleep 2

find_event() {
  local key=$1
  "${CURL[@]}" "$BASE/v1/events?limit=50" "${AUTH[@]}" | python3 -c "
import json, sys
key = '''$key'''
for e in json.load(sys.stdin).get('items') or []:
    if e.get('idempotency_key') == key:
        print(e['id'], e.get('state',''), e.get('type',''))
        sys.exit(0)
sys.exit(1)
"
}

IRR_LINE=$(find_event "$IRR_KEY") || { echo "irrigation event not found" >&2; exit 1; }
DIS_LINE=$(find_event "$DIS_KEY") || { echo "disease event not found" >&2; exit 1; }
IRR_ID=${IRR_LINE%% *}
DIS_ID=${DIS_LINE%% *}

echo
echo "== Console =="
echo "  Open:   $CONSOLE_URL"
echo "  Login:  $USER / $PASS"
echo "  Irr:    $IRR_ID  ($IRR_LINE)"
echo "  Dis:    $DIS_ID  ($DIS_LINE)"
echo

echo "== Duplicate suppress demo =="
publish irrigation.required "$IRR_KEY" critical \
  '{"zone":"A4","farm":"demo-farm","recommended_action":{"target":"farm-controller","command":"irrigation.start","payload":{"zone":"A4","liters":18000}}}'
echo "  re-published same idempotency_key=$IRR_KEY (should suppress)"
echo

echo "== SQL (paste into: podman exec -it fasal-demo-pg psql -U revati -d revati) =="
cat <<SQL

-- Irrigation lifecycle
SELECT id, type, state, idempotency_key, accepted_at, updated_at
FROM relay_events
WHERE id = '$IRR_ID' OR idempotency_key = '$IRR_KEY';

-- Disease event
SELECT id, type, state, idempotency_key, accepted_at
FROM relay_events
WHERE id = '$DIS_ID' OR idempotency_key = '$DIS_KEY';

-- Acks / actions / verifications for this irrigation event
SELECT event_id, actor, decision, created_at FROM relay_acks WHERE event_id = '$IRR_ID';
SELECT event_id, command, idempotency_key, state, provider_id FROM relay_actions WHERE event_id = '$IRR_ID';
SELECT event_id, state, evidence, observed_at FROM relay_verifications WHERE event_id = '$IRR_ID';

-- Duplicate suppressions
SELECT name, value FROM relay_counters WHERE name = 'duplicate_suppressed';

SQL

echo "== Next =="
echo "  1. Approve irrigation in the console (or POST /v1/events/$IRR_ID/ack)"
echo "  2. Pull farm-actions-sub on the gateway"
echo "  3. CTA: https://zyvor.dev/zyvor-revati"
echo "DEMO_READY"
