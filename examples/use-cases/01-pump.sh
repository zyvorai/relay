#!/usr/bin/env bash
# Irrigation and pumps: a critical reading asks for an action, a person approves it,
# and it only counts once the effect is checked.
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
source "$(dirname "$0")/lib.sh"

body='{"type":"irrigation.required","severity":"critical","source":"Pump Room 1",
 "idempotency_key":"pump-'$RUN'",
 "data":{"recommended_action":{"target":"farm-controller","command":"irrigation.start"}}}'

say "A sensor reports that block 4 needs water"
id=$(api POST /v1/events "$body" | json 'd["event"]["id"]')
say "The same message arrives again: nothing happens twice"
api POST /v1/events "$body" | json '"duplicate: %s" % d["duplicate"]'
say "A person approves"
api POST "/v1/events/$id/ack" '{"decision":"approve"}' >/dev/null
wait_state "$id" verified
