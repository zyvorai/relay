#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
BASE=${BASE:-http://127.0.0.1:${RELAY_PORT}}
USER=${RELAY_DEMO_USER:-demo}
PASS=${RELAY_DEMO_PASSWORD:-demo}

echo "[1/6] health"
curl -fsS "$BASE/healthz" >/dev/null

echo "[2/6] login"
LOGIN=$(curl -fsS -X POST "$BASE/v1/auth/login" -H 'content-type: application/json' -d "{\"username\":\"$USER\",\"password\":\"$PASS\"}")
TOKEN=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])' <<<"$LOGIN")
AUTH=(-H "Authorization: Bearer $TOKEN")

echo "[3/6] simulate critical event"
SIM=$(curl -fsS -X POST "$BASE/v1/simulate/irrigation-critical" "${AUTH[@]}")
EVENT=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["id"])' <<<"$SIM")

sleep 2
echo "[4/6] approve"
curl -fsS -X POST "$BASE/v1/events/$EVENT/ack" "${AUTH[@]}" -H 'content-type: application/json' -d '{"decision":"approve","note":"smoke test"}' >/dev/null

echo "[5/6] verify state"
STATE=""
for _ in $(seq 1 45); do
  DETAIL=$(curl -fsS "$BASE/v1/events/$EVENT" "${AUTH[@]}")
  STATE=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["event"]["state"])' <<<"$DETAIL")
  [[ "$STATE" == "verified" ]] && break
  sleep 1
done
if [[ "$STATE" != "verified" ]]; then echo "expected verified, got $STATE" >&2; exit 1; fi

echo "[6/6] duplicate suppression"
KEY="smoke-duplicate-$(date +%s)"
BODY="{\"type\":\"crop.advisory\",\"source\":\"smoke\",\"severity\":\"info\",\"idempotency_key\":\"$KEY\",\"data\":{\"recipient\":\"demo-device-token\"}}"
A=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "$BODY")
B=$(curl -fsS -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "$BODY")
DUP=$(python3 -c 'import json,sys; print(str(json.load(sys.stdin)["duplicate"]).lower())' <<<"$B")
[[ "$DUP" == "true" ]] || { echo "duplicate not suppressed" >&2; exit 1; }
echo "PASS: control loop verified and duplicate suppressed"
