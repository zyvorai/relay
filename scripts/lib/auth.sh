#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Obtain a Relay JWT: RELAY_AUTH_TOKEN, demo login, or Keycloak OIDC exchange.
#
# Lab prod (demo=false):
#   KEYCLOAK_SSH=<user>@<lab-host> \
#   KEYCLOAK_ISSUER=http://auth.<lab-host>.nip.io:30591/realms/relay-chrome \
#   KEYCLOAK_OPERATOR_USER=app-admin KEYCLOAK_OPERATOR_PASSWORD=<password> \
#   BASE=https://<lab-host>:18080 RELAY_TLS_INSECURE=1 \
#   source scripts/lib/auth.sh && relay_auth_setup

_relay_curl() {
  if [[ "${RELAY_TLS_INSECURE:-}" == "1" ]]; then
    command curl -k "$@"
  else
    command curl "$@"
  fi
}

relay_auth_token() {
  if [[ -n "${RELAY_AUTH_TOKEN:-}" ]]; then
    echo "$RELAY_AUTH_TOKEN"
    return 0
  fi

  local resp code
  resp=$(mktemp)
  code=$(_relay_curl -sS -o "$resp" -w '%{http_code}' -X POST "$BASE/v1/auth/login" \
    -H 'content-type: application/json' \
    -d "{\"username\":\"${RELAY_DEMO_USER:-demo}\",\"password\":\"${RELAY_DEMO_PASSWORD:-demo}\"}" 2>/dev/null || echo 000)
  if [[ "$code" == "200" ]]; then
    python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["token"])' "$resp"
    rm -f "$resp"
    return 0
  fi
  rm -f "$resp"

  local issuer="${KEYCLOAK_ISSUER:-${RELAY_OIDC_ISSUER:-}}"
  if [[ -z "$issuer" ]]; then
    echo "relay_auth_token: demo login HTTP $code and no KEYCLOAK_ISSUER/RELAY_OIDC_ISSUER" >&2
    return 1
  fi

  local user="${KEYCLOAK_OPERATOR_USER:-app-admin}"
  local pass="${KEYCLOAK_OPERATOR_PASSWORD:-}"
  if [[ -z "$pass" ]]; then
    echo "relay_auth_token: set KEYCLOAK_OPERATOR_PASSWORD" >&2
    return 1
  fi
  local client="${KEYCLOAK_CLIENT_ID:-zyvor-relay}"
  local kc_resp id_token

  if [[ -n "${KEYCLOAK_SSH:-}" ]]; then
    kc_resp=$(ssh -o BatchMode=yes "$KEYCLOAK_SSH" \
      "curl -sS -X POST '${issuer}/protocol/openid-connect/token' \
      -d 'client_id=${client}&grant_type=password&username=${user}&password=${pass}&scope=openid'") \
      || { echo "relay_auth_token: Keycloak token fetch via SSH failed" >&2; return 1; }
  else
    kc_resp=$(_relay_curl -sS -X POST "${issuer}/protocol/openid-connect/token" \
      -d "client_id=${client}&grant_type=password&username=${user}&password=${pass}&scope=openid") \
      || { echo "relay_auth_token: Keycloak token fetch failed" >&2; return 1; }
  fi

  id_token=$(python3 -c 'import json,sys; print(json.load(sys.stdin).get("id_token",""))' <<<"$kc_resp")
  [[ -n "$id_token" ]] || { echo "relay_auth_token: no id_token from Keycloak: $kc_resp" >&2; return 1; }

  _relay_curl -sS -X POST "$BASE/v1/auth/oidc/exchange" -H 'content-type: application/json' \
    -d "{\"id_token\":\"${id_token}\"}" \
    | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("token"), d; print(d["token"])'
}

relay_auth_setup() {
  local tok
  tok=$(relay_auth_token) || return 1
  RELAY_AUTH_TOKEN="$tok"
  export RELAY_AUTH_TOKEN
  AUTH=(-H "Authorization: Bearer $tok")
  export AUTH
}
