#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Proves the Go, TypeScript and Python SDKs against a real Relay: accept (and the duplicate on a
# repeated key), read, ack, a refused replay, a rejected token, and a webhook message that the server
# really signed, verified by all three SDKs.
#
#   scripts/sdk-test.sh            # SDK_RELAY_PORT (default 18794)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PORT="${SDK_RELAY_PORT:-18794}"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/relay-sdk-test.XXXXXX")"
RELAY_PID=""
cleanup() { [[ -n "$RELAY_PID" ]] && kill "$RELAY_PID" 2>/dev/null || true; wait 2>/dev/null || true; rm -rf "$WORK"; }
trap cleanup EXIT
fail() { echo "FAIL: $*" >&2; tail -n 20 "$WORK/relay.log" >&2 || true; exit 1; }

if (ss -ltn 2>/dev/null || netstat -an 2>/dev/null) | grep -qE "[:.]${PORT}[[:space:]].*LISTEN"; then echo "port $PORT is in use; set SDK_RELAY_PORT" >&2; exit 1; fi

echo "== build and start relay =="
(cd "$ROOT/backend" && go build -o "$WORK/relay" ./cmd/relay)
RELAY_TENANT=demo RELAY_DEMO=true RELAY_DEMO_USER=demo RELAY_DEMO_PASSWORD=demo RELAY_JWT_SECRET=sdk-test RELAY_STORAGE=memory \
  RELAY_ADDR="127.0.0.1:$PORT" "$WORK/relay" >"$WORK/relay.log" 2>&1 &
RELAY_PID=$!
for _ in $(seq 1 60); do curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null && break; sleep 0.25; done
curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null || fail "relay did not start"

jget() { python3 -c "import json,sys; print(json.load(sys.stdin)['$1'])"; }
ADMIN=$(curl -fsS -X POST "http://127.0.0.1:$PORT/v1/auth/login" -H 'content-type: application/json' -d '{"username":"demo","password":"demo"}' | jget token)
KEY=$(curl -fsS -X POST "http://127.0.0.1:$PORT/v1/api-keys" -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' -d '{"name":"sdk-test","role":"operator"}' | jget key)
mkdir -p "$WORK/capture"
export RELAY_URL="http://127.0.0.1:$PORT" RELAY_TOKEN="$KEY" RELAY_ADMIN_TOKEN="$ADMIN" RELAY_CAPTURE_DIR="$WORK/capture"

echo "== go sdk =="
(cd "$ROOT/backend" && go test -tags live -count=1 -run TestLive -v ./pkg/relay | grep -E "^(--- |ok|FAIL|PASS)") || fail "go sdk"
echo "== typescript sdk =="
node "$ROOT/sdk/typescript/live.mjs" || fail "typescript sdk"
echo "== python sdk =="
python3 -I "$ROOT/sdk/python/live.py" || fail "python sdk"
echo "SDK-TEST-PASS"
