#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# L15 — headless Chrome superadmin Tenants-screen regression.
# Not covered by chrome-ui-test.sh (L13), which only drives demo-user
# flows — a superadmin session has no tenant and a different nav/screen
# entirely. See docs/MULTI_TENANCY.md.
#
# Usage:
#   REVATI_SUPERADMIN_USER=root REVATI_SUPERADMIN_PASSWORD=... \
#   REVATI_TLS_INSECURE=1 BASE=https://<lab-host>:8443 ./scripts/chrome-tenants-test.sh
#
# Installs puppeteer-core into scripts/.chrome-ui-deps on first run (shared
# with chrome-ui-test.sh — same dependency, not reinstalled twice).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEPS="$ROOT/scripts/.chrome-ui-deps"
source "$ROOT/scripts/lib/ports.sh"
BASE="${BASE:-https://127.0.0.1:${REVATI_PORT}}"

if [[ -z "${REVATI_SUPERADMIN_USER:-}" || -z "${REVATI_SUPERADMIN_PASSWORD:-}" ]]; then
  echo "REVATI_SUPERADMIN_USER and REVATI_SUPERADMIN_PASSWORD are required (the target must have been" >&2
  echo "deployed/booted with these set — see docs/MULTI_TENANCY.md#roles)." >&2
  exit 2
fi

if [[ "${REVATI_TLS_INSECURE:-}" == "1" ]]; then
  export NODE_TLS_REJECT_UNAUTHORIZED=0
fi

if [[ ! -d "$DEPS/node_modules/puppeteer-core" ]]; then
  echo "== Installing puppeteer-core into scripts/.chrome-ui-deps =="
  mkdir -p "$DEPS"
  (cd "$DEPS" && npm init -y >/dev/null 2>&1 && npm install puppeteer-core@24 --no-save --silent)
fi

export NODE_PATH="$DEPS/node_modules${NODE_PATH:+:$NODE_PATH}"
export BASE
export CHROME_UI_OUT="${CHROME_UI_OUT:-$ROOT/.chrome-ui-out}"

exec node "$ROOT/scripts/chrome-tenants-test.mjs" "$@"
