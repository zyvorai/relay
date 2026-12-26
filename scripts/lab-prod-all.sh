#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Run production-lab verification on your lab host.
#
# Usage:
#   ./scripts/lab-prod-all.sh
#   ./scripts/lab-prod-all.sh --skip-chrome
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
source "${ROOT}/scripts/lib/ports.sh"

SKIP_CHROME=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --skip-chrome) SKIP_CHROME=1; shift ;;
    -h|--help)
      echo "Usage: $0 [--skip-chrome]"
      exit 0
      ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

export BASE="${BASE:?set BASE to the revati URL}"
export GATEWAY="${GATEWAY:?set GATEWAY to the gateway URL}"
export REVATI_TLS_INSECURE="${REVATI_TLS_INSECURE:-1}"
export KEYCLOAK_SSH="${KEYCLOAK_SSH:?set KEYCLOAK_SSH to user@host}"
export KEYCLOAK_ISSUER="${KEYCLOAK_ISSUER:?set KEYCLOAK_ISSUER}"
export KEYCLOAK_OPERATOR_USER="${KEYCLOAK_OPERATOR_USER:-app-admin}"
export KEYCLOAK_OPERATOR_PASSWORD="${KEYCLOAK_OPERATOR_PASSWORD:?set KEYCLOAK_OPERATOR_PASSWORD}"
export EXPECT_OIDC_ENABLED=1
if [[ -z "${GATEWAY_AUTH_TOKEN:-}" && -f /tmp/lab-gateway.token ]]; then
  export GATEWAY_AUTH_TOKEN
  GATEWAY_AUTH_TOKEN="$(tr -d '\n' </tmp/lab-gateway.token)"
  export GATEWAY_AUTH_TOKEN
fi

PASS=0
FAIL=0
SKIP=0
RESULTS=()
TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)

record() {
  local name="$1" status="$2"
  RESULTS+=("$status  $name")
  case "$status" in
    PASS) PASS=$((PASS + 1)) ;;
    FAIL) FAIL=$((FAIL + 1)) ;;
    SKIP) SKIP=$((SKIP + 1)) ;;
  esac
}

run_step() {
  local name="$1"; shift
  echo ""
  echo "════════════════════════════════════════"
  echo " $name"
  echo "════════════════════════════════════════"
  if "$@"; then
    record "$name" PASS
  else
    record "$name" FAIL
    return 1
  fi
}

chmod +x scripts/*.sh 2>/dev/null || true

echo "== lab prod all @ $BASE utc=$TS =="

run_step "health + OIDC config" bash -c '
  curl -fsS "$BASE/healthz" >/dev/null
  curl -fsS "$BASE/readyz" | python3 -c "import json,sys; d=json.load(sys.stdin); assert d.get(\"demo\") is False, d"
  ./scripts/oidc-smoke.sh
' || true

run_step "smoke" ./scripts/smoke.sh || true
run_step "reliability matrix" ./scripts/reliability-matrix.sh || true
run_step "UX API matrix" ./scripts/ux-api-matrix.sh || true
run_step "Fasal scenarios" ./scripts/fasal-scenarios.sh || true
run_step "Fasal pubsub catalog" ./scripts/fasal-pubsub-catalog-smoke.sh || true
run_step "chaos evidence E1–E7" ./scripts/chaos-evidence.sh || true

if [[ "$SKIP_CHROME" -eq 0 ]]; then
  run_step "L13 Chrome UI" ./scripts/chrome-ui-test.sh || true
else
  record "L13 Chrome UI" SKIP
fi

run_step "export settings env + prod gate" bash -c "
  source '${ROOT}/scripts/lib/auth.sh'
  revati_auth_setup
  TOKEN=\"\$REVATI_AUTH_TOKEN\" ./scripts/export-settings-env.sh -o /tmp/lab-revati.env --secrets
  REVATI_PROFILE=prod ./scripts/check-prod-config.sh --env-file /tmp/lab-revati.env
  ./scripts/customer-ready.sh --env-file /tmp/lab-revati.env
" || true

run_step "postgres backup drill (lab)" bash -c '
  ssh -o BatchMode=yes "$KEYCLOAK_SSH" "podman exec fasal-demo-pg pg_dump -U revati revati" | gzip -c | wc -c | python3 -c "
import sys
n=int(sys.stdin.read().strip())
assert n>500, f\"pg_dump too small: {n}\"
print(f\"pg_dump bytes={n}\")
"
' || true

echo ""
echo "════════════════════════════════════════"
echo " Summary"
echo "════════════════════════════════════════"
for line in "${RESULTS[@]}"; do echo "  $line"; done
echo ""
echo "  PASS=$PASS  FAIL=$FAIL  SKIP=$SKIP"
echo ""

{
  echo ""
  echo "## Lab prod all — $TS"
  echo ""
  echo "Host: \`$KEYCLOAK_SSH\` · BASE=$BASE · OIDC=$KEYCLOAK_ISSUER · demo=false"
  echo ""
  echo "| Step | Result |"
  echo "|------|--------|"
  for line in "${RESULTS[@]}"; do
    status=${line%%  *}
    name=${line#*  }
    echo "| $name | $status |"
  done
  echo ""
  echo "PASS=$PASS FAIL=$FAIL SKIP=$SKIP"
} >> "$ROOT/TEST_RESULTS.md"

[[ "$FAIL" -eq 0 ]]
