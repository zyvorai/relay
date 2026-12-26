#!/usr/bin/env bash
# A remote site with a poor link: revati-agent keeps events on disk while Revati is
# out of reach, then forwards each one once. Needs Go.
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
source "$(dirname "$0")/lib.sh"

key=$(api POST /v1/api-keys '{"name":"site-'$RUN'","role":"operator","expires_in_days":1}')
kid=$(echo "$key" | json 'd["api_key"]["id"]')
secret=$(echo "$key" | json 'd["key"]')

tmp=$(mktemp -d)
(cd "$ROOT/backend" && go build -o "$tmp/revati-agent" ./cmd/revati-agent)
port="${AGENT_PORT:-8085}"
pid=""
trap '[ -z "$pid" ] || kill "$pid" 2>/dev/null || true; rm -rf "$tmp"; api DELETE "/v1/api-keys/$kid" >/dev/null' EXIT

start_agent() { # UPSTREAM
  [ -z "$pid" ] || { kill "$pid"; wait "$pid" 2>/dev/null || true; }
  AGENT_LISTEN="127.0.0.1:$port" AGENT_UPSTREAM="$1" AGENT_API_KEY="$secret" AGENT_SPOOL_DIR="$tmp/spool" \
    "$tmp/revati-agent" >"$tmp/agent.log" 2>&1 &
  pid=$!
  for _ in $(seq 1 30); do curl -sf "http://127.0.0.1:$port/healthz" >/dev/null && return; sleep 1; done
  fail "the agent did not start: $(cat "$tmp/agent.log")"
}

say "The link to Revati is down (the agent points at a closed port)"
start_agent http://127.0.0.1:9
curl -sS -o /dev/null -w 'agent answers %{http_code}: the event is on disk\n' "http://127.0.0.1:$port/v1/events" \
  -d '{"type":"firewater.tank.low","severity":"warning","source":"Tank 2","idempotency_key":"tank-'$RUN'"}'

say "The link is back"
start_agent "$BASE"
for _ in $(seq 1 60); do
  n=$(api GET "/v1/events?limit=100" | json 'sum(1 for e in d["items"] if e["idempotency_key"]=="tank-'$RUN'")')
  [ "$n" = 1 ] && break
  sleep 1
done
[ "$n" = 1 ] || fail "expected the event once, found $n"
echo "delivered once"
