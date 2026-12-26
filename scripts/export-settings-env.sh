#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Export admin Settings as an env file for scripts/check-prod-config.sh.
# Usage:
#   TOKEN=… BASE=https://revati.example ./scripts/export-settings-env.sh [-o out.env] [--secrets]
set -euo pipefail
BASE="${BASE:?set BASE to Revati URL}"
TOKEN="${TOKEN:?set TOKEN to admin JWT}"
OUT=""
SECRETS=0
CURL_OPTS=(-fsS)
if [[ "${REVATI_TLS_INSECURE:-}" == "1" ]] || [[ "$BASE" == https://* ]]; then
  # Lab self-signed certs — set REVATI_TLS_INSECURE=0 with a real CA in production.
  if [[ "${REVATI_TLS_INSECURE:-1}" != "0" ]]; then
    CURL_OPTS+=(-k)
  fi
fi
while [[ $# -gt 0 ]]; do
  case "$1" in
    -o|--out) OUT="$2"; shift 2 ;;
    --secrets) SECRETS=1; shift ;;
    -h|--help)
      echo "Usage: BASE=… TOKEN=… $0 [-o file] [--secrets]"
      exit 0
      ;;
    *) echo "unknown: $1" >&2; exit 2 ;;
  esac
done
Q=""
[[ "$SECRETS" -eq 1 ]] && Q="?secrets=1"
BODY=$(curl "${CURL_OPTS[@]}" -H "Authorization: Bearer ${TOKEN}" "${BASE%/}/v1/settings/env${Q}")
if [[ -n "$OUT" ]]; then
  printf '%s' "$BODY" >"$OUT"
  echo "Wrote $OUT"
else
  printf '%s' "$BODY"
fi
echo
echo "Gate: ./scripts/check-prod-config.sh --env-file ${OUT:-<saved.env>}"
