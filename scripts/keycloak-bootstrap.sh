#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# ─────────────────────────────────────────────────────────────
# Provision the lab Keycloak realm/client/groups/user/mapper for
# Relay's enterprise OIDC login via the Admin REST API (idempotent —
# safe to re-run). Avoids driving the admin console UI.
#
# Usage:
#   ./scripts/keycloak-bootstrap.sh [--verify]
#
# Env:
#   KEYCLOAK_URL              default http://175.110.122.71:30180
#   KEYCLOAK_ADMIN_USER       default admin
#   KEYCLOAK_ADMIN_PASSWORD   default Admin@321
#   KEYCLOAK_REALM            default relay-chrome
#   KEYCLOAK_CLIENT_ID        default zyvor-relay
#   KEYCLOAK_OPERATOR_USER    default operator
#   KEYCLOAK_OPERATOR_PASSWORD default Operator@321
#   KEYCLOAK_REDIRECT_URIS    default http://localhost:8081/*,http://127.0.0.1:8081/*
# ─────────────────────────────────────────────────────────────
set -euo pipefail

KEYCLOAK_URL="${KEYCLOAK_URL:-http://175.110.122.71:30180}"
KEYCLOAK_ADMIN_USER="${KEYCLOAK_ADMIN_USER:-admin}"
KEYCLOAK_ADMIN_PASSWORD="${KEYCLOAK_ADMIN_PASSWORD:-Admin@321}"
KEYCLOAK_REALM="${KEYCLOAK_REALM:-relay-chrome}"
KEYCLOAK_CLIENT_ID="${KEYCLOAK_CLIENT_ID:-zyvor-relay}"
KEYCLOAK_OPERATOR_USER="${KEYCLOAK_OPERATOR_USER:-operator}"
KEYCLOAK_OPERATOR_PASSWORD="${KEYCLOAK_OPERATOR_PASSWORD:-Operator@321}"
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

verify_login() {
  info "Password-grant token exchange for ${KEYCLOAK_OPERATOR_USER}@${KEYCLOAK_REALM}"
  local resp
  resp=$(curl -fsS -X POST "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/protocol/openid-connect/token" \
    -d "client_id=${KEYCLOAK_CLIENT_ID}&grant_type=password&username=${KEYCLOAK_OPERATOR_USER}&password=${KEYCLOAK_OPERATOR_PASSWORD}&scope=openid") \
    || fail "token request failed"
  local id_token
  id_token=$(echo "${resp}" | json_field id_token)
  [[ -n "${id_token}" ]] || fail "no id_token in response: ${resp}"
  echo "${id_token}" | python3 -c "
import base64, json, sys
tok = sys.stdin.read().strip().split('.')[1]
tok += '=' * (-len(tok) % 4)
claims = json.loads(base64.urlsafe_b64decode(tok))
groups = claims.get('groups', [])
assert 'relay-operators' in groups, f'relay-operators not in groups claim: {groups}'
print('groups claim OK:', groups)
"
  ok "Live IdP token exchange verified (groups claim includes relay-operators)"
}

if $VERIFY_ONLY; then
  verify_login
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
info "Ensuring groups relay-admins, relay-operators"
ADMIN_GROUP_ID=$(ensure_group relay-admins)
OPERATOR_GROUP_ID=$(ensure_group relay-operators)

# 4. User
info "Ensuring user ${KEYCLOAK_OPERATOR_USER}"
USER_JSON=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/users?username=${KEYCLOAK_OPERATOR_USER}&exact=true")
USER_ID=$(echo "${USER_JSON}" | python3 -c "import json,sys; a=json.load(sys.stdin); print(a[0]['id'] if a else '')")
if [[ -z "${USER_ID}" ]]; then
  curl -fsS "${AUTH[@]}" -X POST "${REALM_BASE}/users" -d "$(python3 -c "
import json
print(json.dumps({
  'username': '${KEYCLOAK_OPERATOR_USER}',
  'email': '${KEYCLOAK_OPERATOR_USER}@relay.local',
  'emailVerified': True,
  'enabled': True,
  'firstName': 'Relay',
  'lastName': 'Operator',
}))
")" || fail "user create failed"
  USER_JSON=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/users?username=${KEYCLOAK_OPERATOR_USER}&exact=true")
  USER_ID=$(echo "${USER_JSON}" | python3 -c "import json,sys; a=json.load(sys.stdin); print(a[0]['id'])")
  ok "User ${KEYCLOAK_OPERATOR_USER} created (${USER_ID})"
else
  ok "User ${KEYCLOAK_OPERATOR_USER} already exists (${USER_ID})"
  # Backfill firstName/lastName — required by this realm's User Profile config;
  # missing values silently block password-grant login ("Account is not fully set up").
  curl -fsS "${AUTH[@]}" -X PUT "${REALM_BASE}/users/${USER_ID}" -d "$(python3 -c "
import json
print(json.dumps({'firstName': 'Relay', 'lastName': 'Operator'}))
")" || fail "user profile backfill failed"
fi

info "Setting password for ${KEYCLOAK_OPERATOR_USER}"
curl -fsS "${AUTH[@]}" -X PUT "${REALM_BASE}/users/${USER_ID}/reset-password" -d "$(python3 -c "
import json
print(json.dumps({'type': 'password', 'value': '${KEYCLOAK_OPERATOR_PASSWORD}', 'temporary': False}))
")" || fail "password reset failed"
ok "Password set"

USER_GROUPS=$(curl -fsS "${AUTH[@]}" "${REALM_BASE}/users/${USER_ID}/groups" | python3 -c "import json,sys; print(','.join(g['id'] for g in json.load(sys.stdin)))")
if [[ ",${USER_GROUPS}," == *",${OPERATOR_GROUP_ID},"* ]]; then
  ok "User already in relay-operators"
else
  curl -fsS "${AUTH[@]}" -X PUT "${REALM_BASE}/users/${USER_ID}/groups/${OPERATOR_GROUP_ID}" || fail "group join failed"
  ok "User joined relay-operators"
fi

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
echo "  groups:   relay-admins, relay-operators"
echo "  user:     ${KEYCLOAK_OPERATOR_USER} (relay-operators)"
echo ""
ok "Keycloak bootstrap complete — re-run anytime, it's idempotent"
echo ""
verify_login
