#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Smoke test for a running AgentOps instance.
# Usage: API_TOKEN=... BASE=http://host:port ./scripts/smoke.sh
set -euo pipefail
BASE="${BASE:?BASE required}"
TOKEN="${API_TOKEN:?API_TOKEN required}"
AUTH=("Authorization: Bearer ${TOKEN}")

echo "== health =="
curl -sf "$BASE/healthz" | grep -q '"ok":true'
curl -sf "$BASE/readyz" | grep -q '"ready":true'
echo OK

echo "== auth gate =="
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/v1/events" -H 'content-type: application/json' -d '{"source":"x","type":"t","severity":"low","subject":"s","message":"m"}')
[[ "$code" == "401" ]] || { echo "expected 401 got $code"; exit 1; }
echo OK

echo "== ingest + correlate =="
curl -sf -X POST "$BASE/v1/events" -H "${AUTH[0]}" -H 'content-type: application/json' -d '{
  "source":"smoke",
  "type":"temperature.high",
  "severity":"high",
  "subject":"smoke-room",
  "message":"smoke test",
  "labels":{"site":"smoke","zone":"smoke-room"},
  "metrics":{"temperature_c":11.0}
}' | grep -q incidents
curl -sf "$BASE/v1/incidents" -H "${AUTH[0]}" | grep -q smoke-room
echo OK

echo "== agent without LLM =="
curl -sf -X POST "$BASE/v1/agent/run" -H "${AUTH[0]}" -H 'content-type: application/json' \
  -d '{"prompt":"ping"}' | grep -qi 'LLM disabled\|final'
echo OK

echo "== approval missing =="
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/v1/approvals/apr_missing/approve" -H "${AUTH[0]}")
[[ "$code" == "404" ]] || { echo "expected 404 got $code"; exit 1; }
echo OK

echo "SMOKE PASS ($BASE)"
