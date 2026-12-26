#!/usr/bin/env bash
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Copyright 2026 Zyvor AI Labs
# ─────────────────────────────────────────────────────────────
# Provision the lab Keycloak realm/client/groups/users/mapper for
# Revati's enterprise OIDC login via the Admin REST API (idempotent —
# safe to re-run). Avoids driving the admin console UI.
#
# Usage:
#   ./scripts/keycloak-bootstrap.sh [--verify]
#
# Env:
#   KEYCLOAK_URL              required, no default
#   KEYCLOAK_ADMIN_USER       default admin
#   KEYCLOAK_ADMIN_PASSWORD   required, no default
#   KEYCLOAK_REALM            default revati-chrome
#   KEYCLOAK_CLIENT_ID        default zyvor-revati
#   KEYCLOAK_OPERATOR_USER    default operator
#   KEYCLOAK_OPERATOR_PASSWORD required, no default
#   KEYCLOAK_ADMIN_APP_USER      default app-admin (Revati revati-admins group, distinct
#                                 from KEYCLOAK_ADMIN_USER which logs into Keycloak itself)
#   KEYCLOAK_ADMIN_APP_PASSWORD  required, no default
#   KEYCLOAK_REDIRECT_URIS    default http://localhost:8081/*,http://127.0.0.1:8081/*
# ─────────────────────────────────────────────────────────────
set -euo pipefail

KEYCLOAK_URL="${KEYCLOAK_URL:?set KEYCLOAK_URL}"
KEYCLOAK_ADMIN_USER="${KEYCLOAK_ADMIN_USER:-admin}"
KEYCLOAK_ADMIN_PASSWORD="${KEYCLOAK_ADMIN_PASSWORD:?set KEYCLOAK_ADMIN_PASSWORD}"
KEYCLOAK_REALM="${KEYCLOAK_REALM:-revati-chrome}"
KEYCLOAK_CLIENT_ID="${KEYCLOAK_CLIENT_ID:-zyvor-revati}"
KEYCLOAK_OPERATOR_USER="${KEYCLOAK_OPERATOR_USER:-operator}"
KEYCLOAK_OPERATOR_PASSWORD="${KEYCLOAK_OPERATOR_PASSWORD:?set KEYCLOAK_OPERATOR_PASSWORD}"
KEYCLOAK_ADMIN_APP_USER="${KEYCLOAK_ADMIN_APP_USER:-app-admin}"
KEYCLOAK_ADMIN_APP_PASSWORD="${KEYCLOAK_ADMIN_APP_PASSWORD:?set KEYCLOAK_ADMIN_APP_PASSWORD}"
IFS=',' read -r -a REDIRECT_URIS <<<"${KEYCLOAK_REDIRECT_URIS:-http://localhost:8081/*,http://127.0.0.1:8081/*}"

VERIFY_ONLY=false
[[ "${1:-}" == "--verify" ]] && VERIFY_ONLY=true

_use_color() { [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; }
if _use_color; then
  C_OK=$'\033[32m'; C_FAIL=$'\033[31m'; C_INFO=$'\033[36m'; C_RST=$'\033[0m'
else
  C_OK= C_FAIL= C_INFO= C_RST=
fi
ok()   { echo "${C_OK}  OK  $*${C_RST}" >&2; }
info() { echo "${C_INFO}  ..  $*${C_RST}" >&2; }
fail() { echo "${C_FAIL}  FAIL  $*${C_RST}" >&2; exit 1; }

json_field() { python3 -c "import json,sys; d=json.load(sys.stdin); print(d.get('$1',''))"; }

admin_token() {
  curl -fsS -X POST "${KEYCLOAK_URL}/realms/master/protocol/openid-connect/token" \
    -d "client_id=admin-cli&grant_type=password&username=${KEYCLOAK_ADMIN_USER}&password=${KEYCLOAK_ADMIN_PASSWORD}" \
    | json_field access_token
}

# verify_login <username> <password> <expected-group>
verify_login() {
  local user="$1" pass="$2" expect_group="$3"
  info "Password-grant token exchange for ${user}@${KEYCLOAK_REALM}"
  local resp
  resp=$(curl -fsS -X POST "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/protocol/openid-connect/token" \
    -d "client_id=${KEYCLOAK_CLIENT_ID}&grant_type=password&username=${user}&password=${pass}&scope=openid") \
    || fail "token request failed for ${user}"
  local id_token
  id_token=$(echo "${resp}" | json_field id_token)
  [[ -n "${id_token}" ]] || fail "no id_token in response for ${user}: ${resp}"
  echo "${id_token}" | python3 -c "
import base64, json, sys
tok = sys.stdin.read().strip().split('.')[1]
tok += '=' * (-len(tok) % 4)
claims = json.loads(base64.urlsafe_b64decode(tok))
groups = claims.get('groups', [])
assert '${expect_group}' in groups, f'${expect_group} not in groups claim: {groups}'
print('groups claim OK:', groups)
"
  ok "Live IdP token exchange verified for ${user} (groups claim includes ${expect_group})"
}

if $VERIFY_ONLY; then
  verify_login "${KEYCLOAK_OPERATOR_USER}" "${KEYCLOAK_OPERATOR_PASSWORD}" revati-operators
  verify_login "${KEYCLOAK_ADMIN_APP_USER}" "${KEYCLOAK_ADMIN_APP_PASSWORD}" revati-admins
  exit 0
fi

info "Fetching admin token from ${KEYCLOAK_URL}"
TOKEN=$(admin_token) || fail "could not obtain admin token — check KEYCLOAK_ADMIN_USER/PASSWORD"
[[ -n "${TOKEN}" ]] || fail "empty admin token"
AUTH=(-H "Authorization: Bearer ${TOKEN}" -H "Content-Type: application/json")
ok "Admin token acquired"

# 1. Realm
info "Ensuring realm ${KEYCLOAK_REALM}"
if curl -fsS "${AUTH[@]}" "${KEYCLOAK_URL}/admin/realms/${KEYCLOAK_REALM}" >/dev/null 2>&1; then
  ok "Realm ${KEYCLOAK_REALM} already exists"
else
  curl -fsS "${AUTH[@]}" -X POST "${KEYCLOAK_URL}/admin/realms" -d "$(python3 -c "
import json
print(json.dumps({'realm': '${KEYCLOAK_REALM}', 'enabled': True, 'sslRequired': 'none'}))
")" || fail "realm create failed"
  ok "Realm ${KEYCLOAK_REALM} created"
fi

REALM_BASE="${KEYCLOAK_URL}/admin/realms/${KEYCLOAK_REALM}"

# 2. Client
info "Ensuring client ${KEYCLOAK_CLIENT_ID}"
CLIENT_JSON=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/clients?clientId=${KEYCLOAK_CLIENT_ID}")
CLIENT_UUID=$(echo "${CLIENT_JSON}" | python3 -c "import json,sys; a=json.load(sys.stdin); print(a[0]['id'] if a else '')")
if [[ -n "${CLIENT_UUID}" ]]; then
  ok "Client ${KEYCLOAK_CLIENT_ID} already exists (${CLIENT_UUID})"
else
  REDIRECTS_JSON=$(python3 -c "import json,sys; print(json.dumps(sys.argv[1:]))" "${REDIRECT_URIS[@]}")
  curl -fsS "${AUTH[@]}" -X POST "${REALM_BASE}/clients" -d "$(python3 -c "
import json
print(json.dumps({
  'clientId': '${KEYCLOAK_CLIENT_ID}',
  'publicClient': True,
  'protocol': 'openid-connect',
  'standardFlowEnabled': True,
  'directAccessGrantsEnabled': True,
  'redirectUris': ${REDIRECTS_JSON},
  'webOrigins': ['+'],
  'enabled': True,
}))
")" || fail "client create failed"
  CLIENT_JSON=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/clients?clientId=${KEYCLOAK_CLIENT_ID}")
  CLIENT_UUID=$(echo "${CLIENT_JSON}" | python3 -c "import json,sys; a=json.load(sys.stdin); print(a[0]['id'])")
  ok "Client ${KEYCLOAK_CLIENT_ID} created (${CLIENT_UUID})"
fi

# 3. Groups
ensure_group() {
  local name="$1"
  local existing
  existing=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/groups?search=${name}" \
    | python3 -c "import json,sys; a=json.load(sys.stdin); m=[g for g in a if g['name']=='${name}']; print(m[0]['id'] if m else '')")
  if [[ -n "${existing}" ]]; then
    ok "Group ${name} already exists"
    echo "${existing}"
    return
  fi
  curl -fsS "${AUTH[@]}" -X POST "${REALM_BASE}/groups" -d "{\"name\":\"${name}\"}" || fail "group ${name} create failed"
  existing=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/groups?search=${name}" \
    | python3 -c "import json,sys; a=json.load(sys.stdin); m=[g for g in a if g['name']=='${name}']; print(m[0]['id'])")
  ok "Group ${name} created"
  echo "${existing}"
}
info "Ensuring groups revati-admins, revati-operators"
ADMIN_GROUP_ID=$(ensure_group revati-admins)
OPERATOR_GROUP_ID=$(ensure_group revati-operators)

# 4. Users — ensure_user <username> <password> <first> <last> <group-id> <group-name>
ensure_user() {
  local user="$1" pass="$2" first="$3" last="$4" group_id="$5" group_name="$6"
  info "Ensuring user ${user}"
  local user_json user_id
  user_json=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/users?username=${user}&exact=true")
  user_id=$(echo "${user_json}" | python3 -c "import json,sys; a=json.load(sys.stdin); print(a[0]['id'] if a else '')")
  if [[ -z "${user_id}" ]]; then
    curl -fsS "${AUTH[@]}" -X POST "${REALM_BASE}/users" -d "$(python3 -c "
import json
print(json.dumps({
  'username': '${user}',
  'email': '${user}@revati.local',
  'emailVerified': True,
  'enabled': True,
  'firstName': '${first}',
  'lastName': '${last}',
}))
")" || fail "user ${user} create failed"
    user_json=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/users?username=${user}&exact=true")
    user_id=$(echo "${user_json}" | python3 -c "import json,sys; a=json.load(sys.stdin); print(a[0]['id'])")
    ok "User ${user} created (${user_id})"
  else
    ok "User ${user} already exists (${user_id})"
    # Backfill firstName/lastName — required by this realm's User Profile config;
    # missing values silently block password-grant login ("Account is not fully set up").
    curl -fsS "${AUTH[@]}" -X PUT "${REALM_BASE}/users/${user_id}" -d "$(python3 -c "
import json
print(json.dumps({'firstName': '${first}', 'lastName': '${last}'}))
")" || fail "user ${user} profile backfill failed"
  fi

  curl -fsS "${AUTH[@]}" -X PUT "${REALM_BASE}/users/${user_id}/reset-password" -d "$(python3 -c "
import json
print(json.dumps({'type': 'password', 'value': '${pass}', 'temporary': False}))
")" || fail "password reset failed for ${user}"
  ok "Password set for ${user}"

  local user_groups
  user_groups=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/users/${user_id}/groups" | python3 -c "import json,sys; print(','.join(g['id'] for g in json.load(sys.stdin)))")
  if [[ ",${user_groups}," == *",${group_id},"* ]]; then
    ok "${user} already in ${group_name}"
  else
    curl -fsS "${AUTH[@]}" -X PUT "${REALM_BASE}/users/${user_id}/groups/${group_id}" || fail "group join failed for ${user}"
    ok "${user} joined ${group_name}"
  fi
}
ensure_user "${KEYCLOAK_OPERATOR_USER}" "${KEYCLOAK_OPERATOR_PASSWORD}" Revati Operator "${OPERATOR_GROUP_ID}" revati-operators
ensure_user "${KEYCLOAK_ADMIN_APP_USER}" "${KEYCLOAK_ADMIN_APP_PASSWORD}" Revati Admin "${ADMIN_GROUP_ID}" revati-admins

# 5. Groups claim mapper on the client's dedicated scope
info "Ensuring groups mapper on client scope"
SCOPE_MAPPERS=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/clients/${CLIENT_UUID}/protocol-mappers/models")
HAS_MAPPER=$(echo "${SCOPE_MAPPERS}" | python3 -c "import json,sys; a=json.load(sys.stdin); print('yes' if any(m['name']=='groups' for m in a) else '')")
if [[ -n "${HAS_MAPPER}" ]]; then
  ok "groups mapper already present"
else
  curl -fsS "${AUTH[@]}" -X POST "${REALM_BASE}/clients/${CLIENT_UUID}/protocol-mappers/models" -d "$(python3 -c "
import json
print(json.dumps({
  'name': 'groups',
  'protocol': 'openid-connect',
  'protocolMapper': 'oidc-group-membership-mapper',
  'config': {
    'full.path': 'false',
    'id.token.claim': 'true',
    'access.token.claim': 'true',
    'userinfo.token.claim': 'true',
    'claim.name': 'groups',
  },
}))
")" || fail "mapper create failed"
  ok "groups mapper created"
fi

echo ""
echo "  realm:    ${KEYCLOAK_REALM}"
echo "  client:   ${KEYCLOAK_CLIENT_ID}"
echo "  groups:   revati-admins, revati-operators"
echo "  users:    ${KEYCLOAK_OPERATOR_USER} (revati-operators), ${KEYCLOAK_ADMIN_APP_USER} (revati-admins)"
echo ""
ok "Keycloak bootstrap complete — re-run anytime, it's idempotent"
echo ""
verify_login "${KEYCLOAK_OPERATOR_USER}" "${KEYCLOAK_OPERATOR_PASSWORD}" revati-operators
verify_login "${KEYCLOAK_ADMIN_APP_USER}" "${KEYCLOAK_ADMIN_APP_PASSWORD}" revati-admins
