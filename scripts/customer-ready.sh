#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: Apache-2.0
#
# Run production config gate + print remaining customer-deploy checklist.
# Usage:
#   ./scripts/customer-ready.sh --env-file /etc/zyvor-relay/customer.env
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
  RELAY_PROFILE=prod "$ROOT/scripts/check-prod-config.sh" --env-file "$ENV_FILE"
else
  RELAY_PROFILE=prod "$ROOT/scripts/check-prod-config.sh"
fi

echo
echo "== 2/2 Remaining manual gates (docs/CUSTOMER_DEPLOY.md) =="
cat <<'EOF'
P0 checklist (must be checked on-site):
  [ ] OIDC login works in the console (admin + operator groups)
  [ ] Real TLS cert trusted by operators (not self-signed lab)
  [ ] Live Action Gateway / FasalJet staging smoke (idempotent retry)
  [ ] Verify probe returns real soil/flow/valve evidence

P1 checklist:
  [ ] Real notify providers (SMTP/SMS/FCM/…) — not mocks
  [ ] Prometheus rules loaded (k8s/prometheus-rules.yaml)
  [ ] RELIABILITY_EVIDENCE_TEMPLATE.md filled for this site (E1–E7)
  [ ] Postgres backup drill documented (RPO/RTO)

P2 / Fasal weeks:
  [ ] Week-1 live event type mapping
  [ ] Week-2 FasalJet live + probe (docs/FASALJET_WEEK2.md)
  [ ] Week-3 DLQ runbook drill (docs/runbooks/DLQ.md)
  [ ] Gateway auth token + network policy if using Pub/Sub gateway

Do not claim Production Ready until P0 is complete and evidence is signed.
Full checklist: docs/CUSTOMER_DEPLOY.md
EOF
