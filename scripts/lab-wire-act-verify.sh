#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Wire lab Act/Verify to fasaljet-adapter and enable GATEWAY_AUTH_TOKEN.
# Prerequisites: adapter on :18091 (lab-fasaljet-deploy.sh), Revati OIDC admin token.
#
# Usage:
#   source scripts/lib/auth.sh && revati_auth_setup
#   ./scripts/lab-wire-act-verify.sh
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
HOST="${LAB_HOST:?set LAB_HOST}"
USER="${LAB_USER:?set LAB_USER}"
PORT="${LAB_REVATI_PORT:-18080}"
BASE="${BASE:-https://${HOST}:${PORT}}"
GATEWAY="${GATEWAY:-http://${HOST}:18083}"
ADAPTER="${ADAPTER:-http://127.0.0.1:18091}"
TOKEN_FILE="${GATEWAY_TOKEN_FILE:-/tmp/lab-gateway.token}"

CURL=(curl -fsS)
if [[ "${REVATI_TLS_INSECURE:-1}" == "1" || "$BASE" == https://* ]]; then
  CURL=(curl -kfsS)
fi

if [[ -z "${REVATI_AUTH_TOKEN:-}" ]]; then
  # shellcheck source=lib/auth.sh
  source "$ROOT/scripts/lib/auth.sh"
  export KEYCLOAK_SSH="${KEYCLOAK_SSH:-${USER}@${HOST}}"
  export KEYCLOAK_ISSUER="${KEYCLOAK_ISSUER:-http://auth.${HOST}.nip.io:30591/realms/revati-chrome}"
  export KEYCLOAK_OPERATOR_USER="${KEYCLOAK_OPERATOR_USER:-app-admin}"
  export KEYCLOAK_OPERATOR_PASSWORD="${KEYCLOAK_OPERATOR_PASSWORD:?set KEYCLOAK_OPERATOR_PASSWORD}"
  export BASE REVATI_TLS_INSECURE=1
  revati_auth_setup
fi

AUTH=(-H "Authorization: Bearer ${REVATI_AUTH_TOKEN}" -H 'content-type: application/json')

echo "== wire Act/Verify + gateway auth @ $BASE =="

# 1) Ensure adapter is up
if ! curl -fsS --max-time 2 "http://${HOST}:18091/healthz" >/dev/null 2>&1; then
  echo "deploying fasaljet-adapter…"
  "$ROOT/scripts/lab-fasaljet-deploy.sh" "$HOST" "$USER"
fi

# 2) Hot-apply Settings (admin) — merge into current editable so we do not wipe OIDC/SMTP
python3 - "$BASE" "$REVATI_AUTH_TOKEN" "$ADAPTER" <<'PY'
import json, os, sys, urllib.request, ssl
base, tok, adapter = sys.argv[1], sys.argv[2], sys.argv[3]
ctx = ssl._create_unverified_context()
req = urllib.request.Request(base + "/v1/settings", headers={"Authorization": "Bearer " + tok})
with urllib.request.urlopen(req, context=ctx) as r:
    cur = json.load(r)["editable"]
cur["action_targets"] = {"farm-controller": adapter + "/v1/actions"}
cur["verify_probe_url"] = adapter + "/v1/telemetry/A4"
body = json.dumps(cur).encode()
req2 = urllib.request.Request(
    base + "/v1/settings", data=body, method="PUT",
    headers={"Authorization": "Bearer " + tok, "Content-Type": "application/json"},
)
with urllib.request.urlopen(req2, context=ctx) as r:
    out = json.load(r)
print("settings hot:", out.get("hot_applied"))
print("action_targets=", (out.get("editable") or {}).get("action_targets"))
print("verify_probe_url=", (out.get("editable") or {}).get("verify_probe_url"))
PY

# 3) Gateway shared secret (lab PoV hardening)
if [[ ! -f "$TOKEN_FILE" ]]; then
  python3 -c 'import secrets; print(secrets.token_urlsafe(24))' >"$TOKEN_FILE"
fi
GW_TOKEN=$(tr -d '\n' <"$TOKEN_FILE")
echo "$GW_TOKEN" | ssh -o BatchMode=yes "${USER}@${HOST}" 'cat >/tmp/lab-gateway.token'

# Refresh Revati JWT for gateway→Revati
printf '%s' "$REVATI_AUTH_TOKEN" | ssh -o BatchMode=yes "${USER}@${HOST}" 'cat >/tmp/lab-revati.jwt'

ssh -o BatchMode=yes "${USER}@${HOST}" bash -s <<REMOTE
set -euo pipefail
GW_TOKEN=\$(cat /tmp/lab-gateway.token)
TOK=\$(cat /tmp/lab-revati.jwt)
pkill -f fasal-pubsub-gateway || true
fuser -k 18083/tcp 2>/dev/null || true
fuser -k 17051/tcp 2>/dev/null || true
sleep 2
cd ~/.deployments/fasal-demo
mkdir -p .run
export REVATI_BASE_URL=https://127.0.0.1:${PORT} REVATI_TLS_INSECURE=1 REVATI_AUTH_TOKEN="\$TOK"
export GATEWAY_HTTP_ADDR=:18083 GATEWAY_GRPC_ADDR=:17051
export GATEWAY_AUTH_TOKEN="\$GW_TOKEN"
nohup ./bin/fasal-pubsub-gateway > .run/gateway.log 2>&1 &
echo \$! > .run/gateway.pid
sleep 2
curl -fsS http://127.0.0.1:18083/healthz
echo
# unauthenticated publish must fail
code=\$(curl -sS -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:18083/v1/projects/fasal-onprem/topics/crop.advisory:publish -H 'content-type: application/json' -d '{"messages":[]}' || true)
echo "unauth publish http=\$code (expect 401)"
code2=\$(curl -sS -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:18083/v1/projects/fasal-onprem/topics/crop.advisory:publish -H "Authorization: Bearer \$GW_TOKEN" -H 'content-type: application/json' -d '{"messages":[]}' || true)
echo "auth publish http=\$code2 (expect 2xx/4xx not 401)"
REMOTE

export GATEWAY_AUTH_TOKEN="$GW_TOKEN"
echo "GATEWAY_AUTH_TOKEN exported (also in $TOKEN_FILE)"
echo "OK: Act→${ADAPTER}/v1/actions  Verify→${ADAPTER}/v1/telemetry/A4  Gateway auth on"
