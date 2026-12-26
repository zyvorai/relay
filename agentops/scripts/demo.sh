#!/bin/sh
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
set -eu
BASE="${BASE:-http://localhost:8080}"
if [ -n "${API_TOKEN:-}" ]; then
  curl -sS -X POST "$BASE/v1/events" \
    -H 'content-type: application/json' \
    -H "Authorization: Bearer ${API_TOKEN}" \
    -d '{
  "source":"demo-sensor",
  "type":"temperature.high",
  "severity":"high",
  "subject":"cold-room-7",
  "message":"Temperature exceeded operating range",
  "labels":{"site":"warehouse-a","zone":"cold-room-7"},
  "metrics":{"temperature_c":12.4}
}'
  echo
  curl -sS "$BASE/v1/incidents" -H "Authorization: Bearer ${API_TOKEN}"
  echo
else
  curl -sS -X POST "$BASE/v1/events" -H 'content-type: application/json' -d '{
  "source":"demo-sensor",
  "type":"temperature.high",
  "severity":"high",
  "subject":"cold-room-7",
  "message":"Temperature exceeded operating range",
  "labels":{"site":"warehouse-a","zone":"cold-room-7"},
  "metrics":{"temperature_c":12.4}
}'
  echo
  curl -sS "$BASE/v1/incidents"
  echo
fi
