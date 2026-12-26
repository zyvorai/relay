#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# L13 — headless Chrome operator-console regression.
# Usage:
#   REVATI_TLS_INSECURE=1 BASE=https://<lab-host>:18080 ./scripts/chrome-ui-test.sh
#
# Installs puppeteer-core into scripts/.chrome-ui-deps on first run (local only).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEPS="$ROOT/scripts/.chrome-ui-deps"
source "$ROOT/scripts/lib/ports.sh"
source "$ROOT/scripts/lib/auth.sh"
BASE="${BASE:-https://127.0.0.1:${REVATI_PORT}}"

if [[ ! -d "$DEPS/node_modules/puppeteer-core" ]]; then
  echo "== Installing puppeteer-core into scripts/.chrome-ui-deps =="
  mkdir -p "$DEPS"
  (cd "$DEPS" && npm init -y >/dev/null 2>&1 && npm install puppeteer-core@24 --no-save --silent)
fi

export NODE_PATH="$DEPS/node_modules${NODE_PATH:+:$NODE_PATH}"
export BASE
revati_auth_setup
export REVATI_AUTH_TOKEN
export CHROME_UI_OUT="${CHROME_UI_OUT:-$ROOT/.chrome-ui-out}"

exec node "$ROOT/scripts/chrome-ui-test.mjs" "$@"
