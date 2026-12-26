#!/usr/bin/env bash
# An AI agent may propose an action. Only a person can approve it.
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
source "$(dirname "$0")/lib.sh"

key=$(api POST /v1/api-keys '{"name":"assistant-'$RUN'","role":"agent","expires_in_days":1}')
kid=$(echo "$key" | json 'd["api_key"]["id"]')
secret=$(echo "$key" | json 'd["key"]')
trap 'api DELETE "/v1/api-keys/$kid" >/dev/null' EXIT

say "The agent proposes starting a pump"
id=$(api POST /v1/events '{"type":"irrigation.required","severity":"critical","source":"assistant",
 "idempotency_key":"agent-'$RUN'",
 "data":{"recommended_action":{"target":"farm-controller","command":"irrigation.start"}}}' "$secret" | json 'd["event"]["id"]')

say "The agent tries to approve its own proposal"
code=$(curl -sS -o /dev/null -w '%{http_code}' -X POST "$BASE/v1/events/$id/ack" \
  -H "Authorization: Bearer $secret" -d '{"decision":"approve"}')
[ "$code" = 403 ] || fail "an agent key got $code when approving"
echo "refused (403)"

say "A person approves"
api POST "/v1/events/$id/ack" '{"decision":"approve"}' >/dev/null
wait_state "$id" verified
