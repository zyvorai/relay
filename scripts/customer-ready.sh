#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Run production config gate + print remaining customer-deploy checklist.
# Config can be completed remotely via admin Settings (docs/CUSTOMER_HANDOFF.md).
# Usage:
#   ./scripts/customer-ready.sh --env-file /etc/zyvor-revati/customer.env
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ENV_FILE=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --env-file) ENV_FILE="$2"; shift 2 ;;
    -h|--help)
      echo "Usage: $0 --env-file FILE"
      exit 0
      ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

echo "== 1/2 Production config gate =="
if [[ -n "$ENV_FILE" ]]; then
  REVATI_PROFILE=prod "$ROOT/scripts/check-prod-config.sh" --env-file "$ENV_FILE"
else
  REVATI_PROFILE=prod "$ROOT/scripts/check-prod-config.sh"
fi

echo
echo "== 2/2 Remaining customer-owned gates (remote via Settings + their IdP/certs) =="
cat <<'EOF'
Repo engineering is complete for self-serve config (docs/CUSTOMER_HANDOFF.md).

P0 — customer / partner performs (no Zyvor site visit required for Revati knobs):
  [ ] Settings: REVATI_DEMO=false + strong JWT
  [ ] Settings: OIDC issuer/client/redirect/groups — SSO works for admin+operator
  [ ] Trusted TLS (Settings paths + restart, or ingress)
  [ ] Settings: live Action Gateway / FasalJet (no mock://) + verify probe
  [ ] Migration 006_settings.sql applied; Settings save works

P1:
  [ ] Real notify endpoints in Settings
  [ ] Prometheus rules + chaos evidence E1–E7 + Postgres/Atlas backup drill

Export Settings → env for the gate:
  TOKEN=… BASE=https://… ./scripts/export-settings-env.sh -o /tmp/revati.env --secrets
  ./scripts/check-prod-config.sh --env-file /tmp/revati.env

Full checklist: docs/CUSTOMER_DEPLOY.md · handoff: docs/CUSTOMER_HANDOFF.md
EOF
