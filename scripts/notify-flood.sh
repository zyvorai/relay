#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Synthetic notify flood: accept many advisories quickly; assert API stays up and backlog drains.
# Usage: BASE=http://127.0.0.1:8080 COUNT=200 ./scripts/notify-flood.sh
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
BASE=${BASE:-http://127.0.0.1:${REVATI_PORT}}
USER=${REVATI_DEMO_USER:-demo}
PASS=${REVATI_DEMO_PASSWORD:-demo}
COUNT=${COUNT:-200}
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

echo "== notify flood @ $BASE count=$COUNT =="
curl -fsS "$BASE/healthz" >/dev/null
LOGIN=$(curl -fsS -X POST "$BASE/v1/auth/login" -H 'content-type: application/json' -d "{\"username\":\"$USER\",\"password\":\"$PASS\"}")
TOKEN=$(python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])' <<<"$LOGIN")
AUTH=(-H "Authorization: Bearer $TOKEN")

START=$(python3 -c 'import time; print(time.time())')
for i in $(seq 1 "$COUNT"); do
  KEY="flood-$START-$i"
  BODY="{\"type\":\"crop.advisory\",\"source\":\"flood\",\"severity\":\"info\",\"idempotency_key\":\"$KEY\",\"data\":{\"recipient\":\"demo-device-token\"}}"
  # Accept must stay fast even under flood
  code=$(curl -sS -o /tmp/flood-accept.json -w '%{http_code}' --max-time 5 -X POST "$BASE/v1/events" "${AUTH[@]}" -H 'content-type: application/json' -d "$BODY")
  [[ "$code" == "200" || "$code" == "201" || "$code" == "202" ]] || {
    echo "accept failed HTTP $code on i=$i" >&2
    cat /tmp/flood-accept.json >&2
    exit 1
  }
done
ELAPSED=$(python3 -c "import time; print(round(time.time()-$START, 3))")
echo "accepted $COUNT events in ${ELAPSED}s"

# Wait for notify backlog to drain (info severity deferred ~1s + workers)
deadline=$((SECONDS + 120))
while (( SECONDS < deadline )); do
  ready=$(curl -fsS "$BASE/readyz" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("status",""))')
  [[ "$ready" == "ready" || "$ready" == "ok" ]] || { echo "readyz=$ready" >&2; exit 1; }
  # metrics endpoint exposes pending gauges after scrape side effects
  curl -fsS "$BASE/metrics" >/tmp/flood-metrics.txt || true
  pending=$(python3 - <<'PY'
import re
text=open("/tmp/flood-metrics.txt").read()
# sum notify_initial pending if present
vals=re.findall(r'revati_jobs_pending\{kind="notify_initial"\}\s+([0-9.]+)', text)
pub=re.findall(r'revati_jobs_pending\{kind="publish_event"\}\s+([0-9.]+)', text)
n=sum(float(v) for v in vals)+sum(float(v) for v in pub)
print(int(n))
PY
)
  echo "  pending notify/publish jobs≈$pending"
  if [[ "$pending" -eq 0 ]]; then
    echo "PASS: flood drained; accept wall=${ELAPSED}s"
    exit 0
  fi
  sleep 2
done
echo "FAIL: notify backlog did not drain in time" >&2
exit 1
