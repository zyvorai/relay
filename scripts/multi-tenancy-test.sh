#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# L14 — multi-tenancy API smoke test (curl-only, no Chrome). Proves tenant
# CRUD, per-tenant data + dispatch isolation, category-scoped purge, the
# admin audit trail, token revocation, and rate limiting end to end against
# a live Revati — see docs/MULTI_TENANCY.md / docs/SECURITY.md.
#
# Requires a target booted with REVATI_SUPERADMIN_USER/PASSWORD set.
# Creates two disposable tenants (deleted at the end, even on failure).
#
# Step 9 deliberately exhausts the login rate limit (REVATI_LOGIN_RATE_LIMIT,
# default 10/min) from this machine's IP to prove it trips — run this
# standalone, not immediately before another script that needs to log in
# from the same source (it would see 429s for the rest of that window).
# That's also why this isn't chained into lab-prod-all.sh/verify-all.sh.
#
# Usage:
#   REVATI_SUPERADMIN_USER=root REVATI_SUPERADMIN_PASSWORD=... \
#   REVATI_TLS_INSECURE=1 BASE=https://<lab-host>:8443 ./scripts/multi-tenancy-test.sh
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
source "$(cd "$(dirname "$0")" && pwd)/lib/auth.sh"
BASE=${BASE:-http://127.0.0.1:${REVATI_PORT}}

if [[ -z "${REVATI_SUPERADMIN_USER:-}" || -z "${REVATI_SUPERADMIN_PASSWORD:-}" ]]; then
  echo "REVATI_SUPERADMIN_USER and REVATI_SUPERADMIN_PASSWORD are required" >&2
  exit 2
fi

SUFFIX=$(date +%s)
TENANT_A="mtcheck-a-${SUFFIX}"
TENANT_B="mtcheck-b-${SUFFIX}"

cleanup() {
  local sa
  sa=$(_revati_curl -sS -X POST "$BASE/v1/auth/login" -H 'content-type: application/json' \
    -d "{\"username\":\"${REVATI_SUPERADMIN_USER}\",\"password\":\"${REVATI_SUPERADMIN_PASSWORD}\"}" \
    | python3 -c 'import json,sys; print(json.load(sys.stdin).get("token",""))' 2>/dev/null || true)
  [[ -n "$sa" ]] || return 0
  _revati_curl -sS -X DELETE "$BASE/v1/tenants/$TENANT_A" -H "Authorization: Bearer $sa" \
    -d "{\"confirm\":\"$TENANT_A\"}" >/dev/null 2>&1 || true
  _revati_curl -sS -X DELETE "$BASE/v1/tenants/$TENANT_B" -H "Authorization: Bearer $sa" \
    -d "{\"confirm\":\"$TENANT_B\"}" >/dev/null 2>&1 || true
}
trap cleanup EXIT

jget() { python3 -c "import json,sys; print(json.load(sys.stdin)$1)"; }

echo "[1/10] superadmin login"
SA_RESP=$(_revati_curl -fsS -X POST "$BASE/v1/auth/login" -H 'content-type: application/json' \
  -d "{\"username\":\"${REVATI_SUPERADMIN_USER}\",\"password\":\"${REVATI_SUPERADMIN_PASSWORD}\"}")
SA_TOK=$(jget '["token"]' <<<"$SA_RESP")
[[ -n "$SA_TOK" ]] || { echo "superadmin login failed: $SA_RESP" >&2; exit 1; }
SA_AUTH=(-H "Authorization: Bearer $SA_TOK")

echo "[2/10] provision two disposable tenants ($TENANT_A demo, $TENANT_B sensors)"
A_RESP=$(_revati_curl -fsS -X PUT "$BASE/v1/tenants/$TENANT_A" "${SA_AUTH[@]}" -d '{"template_id":"demo"}')
B_RESP=$(_revati_curl -fsS -X PUT "$BASE/v1/tenants/$TENANT_B" "${SA_AUTH[@]}" -d '{"template_id":"sensors"}')
A_PW=$(jget '["demo_password"]' <<<"$A_RESP")
B_PW=$(jget '["demo_password"]' <<<"$B_RESP")
[[ -n "$A_PW" && -n "$B_PW" ]] || { echo "tenant provisioning missing demo_password: $A_RESP / $B_RESP" >&2; exit 1; }

echo "[3/10] demo login into each tenant"
A_TOK=$(_revati_curl -fsS -X POST "$BASE/v1/auth/login" -d "{\"username\":\"demo\",\"password\":\"$A_PW\",\"tenant\":\"$TENANT_A\"}" | jget '["token"]')
B_TOK=$(_revati_curl -fsS -X POST "$BASE/v1/auth/login" -d "{\"username\":\"demo\",\"password\":\"$B_PW\",\"tenant\":\"$TENANT_B\"}" | jget '["token"]')
[[ -n "$A_TOK" && -n "$B_TOK" ]] || { echo "tenant demo login failed" >&2; exit 1; }
A_AUTH=(-H "Authorization: Bearer $A_TOK")
B_AUTH=(-H "Authorization: Bearer $B_TOK")

echo "[4/10] event isolation: post to A, confirm absent from B"
_revati_curl -fsS -X POST "$BASE/v1/events" "${A_AUTH[@]}" -d "{\"type\":\"crop.advisory\",\"severity\":\"info\",\"source\":\"mt-test\",\"idempotency_key\":\"$TENANT_A-1\"}" >/dev/null
A_EVENTS=$(_revati_curl -fsS "$BASE/v1/events" "${A_AUTH[@]}" | jget '["items"]' | python3 -c 'import json,sys; print(len(eval(sys.stdin.read())))')
B_EVENTS=$(_revati_curl -fsS "$BASE/v1/events" "${B_AUTH[@]}" | jget '["items"]' | python3 -c 'import json,sys; print(len(eval(sys.stdin.read())))')
[[ "$A_EVENTS" == "1" ]] || { echo "expected 1 event in A, got $A_EVENTS" >&2; exit 1; }
[[ "$B_EVENTS" == "0" ]] || { echo "expected 0 events in B (isolation breach), got $B_EVENTS" >&2; exit 1; }

echo "[5/10] dispatch isolation: distinct action targets, apply+run a category on each"
_revati_curl -fsS -X PUT "$BASE/v1/settings" "${A_AUTH[@]}" -d '{"action_targets":{"farm-controller":"mock://mt-a-target"}}' >/dev/null
_revati_curl -fsS -X PUT "$BASE/v1/settings" "${B_AUTH[@]}" -d '{"action_targets":{"firewater-controller":"mock://mt-b-target"}}' >/dev/null
_revati_curl -fsS -X POST "$BASE/v1/categories/cat_farm/apply" "${A_AUTH[@]}" >/dev/null
_revati_curl -fsS -X POST "$BASE/v1/categories/cat_firewater/apply" "${B_AUTH[@]}" >/dev/null
A_EVT=$(_revati_curl -fsS -X POST "$BASE/v1/events" "${A_AUTH[@]}" -d '{"type":"irrigation.required","severity":"critical","source":"mt-test","idempotency_key":"'"$TENANT_A"'-irr1","data":{"recommended_action":{"target":"farm-controller","command":"irrigation.start","payload":{}}}}' | jget '["event"]["id"]')
B_EVT=$(_revati_curl -fsS -X POST "$BASE/v1/events" "${B_AUTH[@]}" -d '{"type":"firewater.tank.low","severity":"critical","source":"mt-test","idempotency_key":"'"$TENANT_B"'-fw1","data":{"recommended_action":{"target":"firewater-controller","command":"pump.start","payload":{}}}}' | jget '["event"]["id"]')
_revati_curl -fsS -X POST "$BASE/v1/events/$A_EVT/ack" "${A_AUTH[@]}" -d '{"decision":"approve"}' >/dev/null
_revati_curl -fsS -X POST "$BASE/v1/events/$B_EVT/ack" "${B_AUTH[@]}" -d '{"decision":"approve"}' >/dev/null
# Poll rather than a fixed sleep — worker-poll + verify latency varies a lot
# between memory (near-instant) and a real Postgres backend.
A_STATE="" B_STATE=""
for _ in $(seq 1 30); do
  A_STATE=$(_revati_curl -fsS "$BASE/v1/events/$A_EVT" "${A_AUTH[@]}" | jget '["event"]["state"]')
  B_STATE=$(_revati_curl -fsS "$BASE/v1/events/$B_EVT" "${B_AUTH[@]}" | jget '["event"]["state"]')
  [[ "$A_STATE" == "verified" && "$B_STATE" == "verified" ]] && break
  sleep 1
done
[[ "$A_STATE" == "verified" ]] || { echo "tenant A action did not dispatch/verify: state=$A_STATE" >&2; exit 1; }
[[ "$B_STATE" == "verified" ]] || { echo "tenant B action did not dispatch/verify: state=$B_STATE" >&2; exit 1; }

echo "[6/10] category-scoped purge: purge B's firewater category, A unaffected"
PURGE_RESP=$(_revati_curl -fsS -X POST "$BASE/v1/categories/cat_firewater/purge" "${B_AUTH[@]}" -d '{"confirm":"cat_firewater"}')
DELETED=$(jget '["events_deleted"]' <<<"$PURGE_RESP")
[[ "$DELETED" -ge "1" ]] || { echo "expected >=1 events_deleted, got $DELETED" >&2; exit 1; }
B_EVENTS_AFTER=$(_revati_curl -fsS "$BASE/v1/events" "${B_AUTH[@]}" | jget '["items"]' | python3 -c 'import json,sys; print(len(eval(sys.stdin.read())))')
[[ "$B_EVENTS_AFTER" == "0" ]] || { echo "expected 0 events in B after purge, got $B_EVENTS_AFTER" >&2; exit 1; }
A_EVENTS_AFTER=$(_revati_curl -fsS "$BASE/v1/events" "${A_AUTH[@]}" | jget '["items"]' | python3 -c 'import json,sys; print(len(eval(sys.stdin.read())))')
[[ "$A_EVENTS_AFTER" -ge "1" ]] || { echo "tenant A lost events after B's purge (isolation breach)" >&2; exit 1; }

echo "[7/10] admin audit trail records the actions above"
AUDIT=$(_revati_curl -fsS "$BASE/v1/admin-audit?tenant=$TENANT_B" "${SA_AUTH[@]}")
echo "$AUDIT" | grep -q "category.purge" || { echo "admin audit missing category.purge for $TENANT_B: $AUDIT" >&2; exit 1; }

echo "[8/10] token revocation: A's token works, logout, then rejected"
_revati_curl -fsS -o /dev/null "$BASE/v1/dashboard" "${A_AUTH[@]}"
_revati_curl -fsS -X POST "$BASE/v1/auth/logout" "${A_AUTH[@]}" >/dev/null
REVOKED_CODE=$(_revati_curl -sS -o /dev/null -w '%{http_code}' "$BASE/v1/dashboard" "${A_AUTH[@]}")
[[ "$REVOKED_CODE" == "401" ]] || { echo "expected 401 after logout, got $REVOKED_CODE" >&2; exit 1; }

echo "[9/10] rate limiting: login is throttled under rapid retries"
CODES=""
for _ in $(seq 1 15); do
  c=$(_revati_curl -sS -o /dev/null -w '%{http_code}' -X POST "$BASE/v1/auth/login" -d '{"username":"nope","password":"nope"}')
  CODES="$CODES $c"
done
[[ "$CODES" == *"429"* ]] || { echo "expected a 429 among rapid login attempts, got:$CODES" >&2; exit 1; }

echo "[10/10] cleanup: delete both disposable tenants"
_revati_curl -fsS -X DELETE "$BASE/v1/tenants/$TENANT_A" "${SA_AUTH[@]}" -d "{\"confirm\":\"$TENANT_A\"}" >/dev/null
_revati_curl -fsS -X DELETE "$BASE/v1/tenants/$TENANT_B" "${SA_AUTH[@]}" -d "{\"confirm\":\"$TENANT_B\"}" >/dev/null
TENANTS_AFTER=$(_revati_curl -fsS "$BASE/v1/tenants" "${SA_AUTH[@]}")
echo "$TENANTS_AFTER" | grep -q "$TENANT_A" && { echo "tenant $TENANT_A still present after delete" >&2; exit 1; }
echo "$TENANTS_AFTER" | grep -q "$TENANT_B" && { echo "tenant $TENANT_B still present after delete" >&2; exit 1; }

echo "PASS: multi-tenancy isolation, dispatch, purge, audit, revocation, and rate limiting all verified"
