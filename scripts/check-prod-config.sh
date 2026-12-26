#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Fail closed for production-like Relay profiles.
# Usage:
#   RELAY_PROFILE=prod ./scripts/check-prod-config.sh
#   ./scripts/check-prod-config.sh --env-file /path/to/.env
set -euo pipefail

PROFILE="${RELAY_PROFILE:-prod}"
ENV_FILE=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --env-file) ENV_FILE="$2"; shift 2 ;;
    --profile) PROFILE="$2"; shift 2 ;;
    -h|--help)
      echo "Usage: RELAY_PROFILE=prod $0 [--env-file FILE]"
      exit 0
      ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

if [[ -n "$ENV_FILE" ]]; then
  # shellcheck disable=SC1090
  set -a; source "$ENV_FILE"; set +a
fi

fail=0
die() { echo "FAIL: $*" >&2; fail=1; }

if [[ "$PROFILE" != "prod" && "$PROFILE" != "production" ]]; then
  echo "OK: profile=$PROFILE (skipping hard prod gates)"
  exit 0
fi

echo "Checking production Relay config (profile=$PROFILE)…"

demo="${RELAY_DEMO:-true}"
demo_lc=$(printf '%s' "$demo" | tr '[:upper:]' '[:lower:]')
if [[ "$demo_lc" == "true" || "$demo" == "1" ]]; then
  die "RELAY_DEMO must be false for production"
fi

secret="${RELAY_JWT_SECRET:-change-me-in-production}"
weak=('' 'change-me-in-production' 'secret' 'changeme' 'demo' 'relay')
for w in "${weak[@]}"; do
  if [[ "$secret" == "$w" ]]; then
    die "RELAY_JWT_SECRET is weak or default ($w)"
  fi
done
if [[ ${#secret} -lt 24 ]]; then
  die "RELAY_JWT_SECRET must be at least 24 characters"
fi

storage="${RELAY_STORAGE:-memory}"
if [[ "$storage" != "postgres" ]]; then
  die "RELAY_STORAGE must be postgres for production (got $storage)"
fi
if [[ -z "${DATABASE_URL:-}" ]]; then
  die "DATABASE_URL is required for production"
fi

base="${RELAY_PUBLIC_BASE_URL:-}"
if [[ -z "$base" ]]; then
  die "RELAY_PUBLIC_BASE_URL is required (use https://…)"
elif [[ "$base" != https://* ]]; then
  die "RELAY_PUBLIC_BASE_URL must be https://… (got $base) — see k8s/ingress-tls.example.yaml"
fi

if [[ -z "${RELAY_OIDC_ISSUER:-}" || -z "${RELAY_OIDC_CLIENT_ID:-}" ]]; then
  die "RELAY_OIDC_ISSUER and RELAY_OIDC_CLIENT_ID are required for production IdP (OIDC + RBAC)"
fi
if [[ -z "${RELAY_OIDC_REDIRECT_URI:-}" ]]; then
  die "RELAY_OIDC_REDIRECT_URI is required (must match HTTPS console URL)"
elif [[ "${RELAY_OIDC_REDIRECT_URI}" != https://* ]]; then
  die "RELAY_OIDC_REDIRECT_URI must be https://… (got ${RELAY_OIDC_REDIRECT_URI})"
fi
if [[ -z "${RELAY_OIDC_ADMIN_GROUPS:-}" || -z "${RELAY_OIDC_OPERATOR_GROUPS:-}" ]]; then
  die "RELAY_OIDC_ADMIN_GROUPS and RELAY_OIDC_OPERATOR_GROUPS are required for RBAC"
fi

if [[ -z "${RELAY_VERIFY_PROBE_URL:-}" ]]; then
  die "RELAY_VERIFY_PROBE_URL is required for production (delay-only verify is PoV-only) — set a telemetry URL or ensure every critical event carries data.verification_probe and set a default probe URL anyway"
fi

targets="${RELAY_ACTION_TARGETS:-}"
if [[ "$targets" == *"mock://"* ]]; then
  die "RELAY_ACTION_TARGETS still uses mock:// — point at Action Gateway or customer adapter"
fi

if [[ $fail -ne 0 ]]; then
  echo "Production config gate FAILED" >&2
  exit 1
fi
echo "OK: production config gate passed"
exit 0
