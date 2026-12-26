#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Browser e2e for the operator console: builds the console + relay, starts an
# in-memory relay that serves the console, and drives it with Playwright.
#
#   scripts/e2e-ui.sh                 # build everything, run, tear down
#   SKIP_BUILD=1 scripts/e2e-ui.sh    # reuse the previous console export / binary
#   CHROME_PATH=/path/to/chrome ...   # otherwise the installed stable Chrome is used
#
# Port: E2E_UI_PORT (default 18756), kept off the common 8080 so it can run on
# a shared host. Scratch files go to a temp dir that is removed on exit.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export E2E_UI_PORT="${E2E_UI_PORT:-18756}"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/relay-e2e-ui.XXXXXX")"
PID=""

cleanup() {
  [[ -n "$PID" ]] && kill "$PID" 2>/dev/null || true
  [[ -n "$PID" ]] && wait "$PID" 2>/dev/null || true
  rm -rf "$WORK"
}
trap cleanup EXIT

if (ss -ltn 2>/dev/null || netstat -an 2>/dev/null) | grep -qE "[:.]${E2E_UI_PORT}[[:space:]].*LISTEN"; then
  echo "port ${E2E_UI_PORT} is already in use; set E2E_UI_PORT" >&2
  exit 1
fi

if [[ -z "${SKIP_BUILD:-}" ]]; then
  [[ -d "$ROOT/frontend/node_modules" ]] || (cd "$ROOT/frontend" && npm ci --no-audit --no-fund)
  "$ROOT/scripts/build-webui.sh"
fi
(cd "$ROOT/backend" && go build -o "$WORK/relay" ./cmd/relay)

(cd "$ROOT/e2e" && [[ -d node_modules/@playwright ]] || PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 npm ci --no-audit --no-fund)

# Every test signs in from 127.0.0.1; the default 10 logins/min would trip the limiter mid-suite.
RELAY_LOGIN_RATE_LIMIT=1000 RELAY_TENANT=demo RELAY_DEMO=true RELAY_DEMO_USER=demo RELAY_DEMO_PASSWORD=demo \
  RELAY_JWT_SECRET=e2e RELAY_STORAGE=memory RELAY_ADDR="127.0.0.1:${E2E_UI_PORT}" \
  RELAY_ACTION_TARGETS='farm-controller=mock://farm-controller' \
  "$WORK/relay" >"$WORK/relay.log" 2>&1 &
PID=$!

for _ in $(seq 1 60); do
  curl -sf "http://127.0.0.1:${E2E_UI_PORT}/healthz" >/dev/null && break
  kill -0 "$PID" 2>/dev/null || { echo "relay exited early:" >&2; cat "$WORK/relay.log" >&2; exit 1; }
  sleep 0.5
done

rc=0
(cd "$ROOT/e2e" && npx playwright test "$@") || rc=$?
if [[ $rc -ne 0 ]]; then echo "--- relay log (tail) ---"; tail -n 30 "$WORK/relay.log"; fi
exit $rc
