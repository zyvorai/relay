#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Proves the Go, TypeScript and Python SDKs against a real Revati: accept (and the duplicate on a
# repeated key), read, ack, a refused replay, a rejected token, and a webhook message that the server
# really signed, verified by all three SDKs.
#
#   scripts/sdk-test.sh            # SDK_REVATI_PORT (default 18794)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PORT="${SDK_REVATI_PORT:-18794}"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/revati-sdk-test.XXXXXX")"
REVATI_PID=""
cleanup() { [[ -n "$REVATI_PID" ]] && kill "$REVATI_PID" 2>/dev/null || true; wait 2>/dev/null || true; rm -rf "$WORK"; }
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; tail -n 20 "$WORK/revati.log" >&2 || true; exit 1; }

if (ss -ltn 2>/dev/null || netstat -an 2>/dev/null) | grep -qE "[:.]${PORT}[[:space:]].*LISTEN"; then echo "port $PORT is in use; set SDK_REVATI_PORT" >&2; exit 1; fi

echo "== build and start revati =="
(cd "$ROOT/backend" && go build -o "$WORK/revati" ./cmd/revati)
REVATI_TENANT=demo REVATI_DEMO=true REVATI_DEMO_USER=demo REVATI_DEMO_PASSWORD=demo REVATI_JWT_SECRET=sdk-test REVATI_STORAGE=memory \
  REVATI_ADDR="127.0.0.1:$PORT" "$WORK/revati" >"$WORK/revati.log" 2>&1 &
REVATI_PID=$!
for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null && break; sleep 0.25; done
curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null || fail "revati did not start"

jget() { python3 -c "import json,sys; print(json.load(sys.stdin)['$1'])"; }
ADMIN=$(curl -fsS -X POST "http://127.0.0.1:$PORT/v1/auth/login" -H 'content-type: application/json' -d '{"username":"demo","password":"demo"}' | jget token)
KEY=$(curl -fsS -X POST "http://127.0.0.1:$PORT/v1/api-keys" -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' -d '{"name":"sdk-test","role":"operator"}' | jget key)
mkdir -p "$WORK/capture"
export REVATI_URL="http://127.0.0.1:$PORT" REVATI_TOKEN="$KEY" REVATI_ADMIN_TOKEN="$ADMIN" REVATI_CAPTURE_DIR="$WORK/capture"

echo "== go sdk =="
(cd "$ROOT/backend" && go test -tags live -count=1 -run TestLive -v ./pkg/revati | grep -E "^(--- |ok|FAIL|PASS)") || fail "go sdk"
echo "== typescript sdk =="
node "$ROOT/sdk/typescript/live.mjs" || fail "typescript sdk"
echo "== python sdk =="
python3 -I "$ROOT/sdk/python/live.py" || fail "python sdk"
echo "SDK-TEST-PASS"
