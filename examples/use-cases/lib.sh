# Shared helpers for the use-case scripts. Source it; do not run it.
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
set -euo pipefail
BASE="${BASE:-http://localhost:8080}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
RUN="${RUN:-$(date +%s)-$$}" # makes idempotency keys new on every run

json() { python3 -c 'import json,sys; d=json.load(sys.stdin); print(eval(sys.argv[1]))' "$1"; }
say() { printf '\n== %s\n' "$*"; }
fail() { echo "FAIL: $*" >&2; exit 1; }

# The quickstart's demo sign-in, unless TOKEN is already set.
TOKEN="${TOKEN:-$(curl -sf "$BASE/v1/auth/login" -d '{"username":"demo","password":"demo"}' | json 'd["token"]')}" ||
  fail "cannot sign in to $BASE; start the quickstart first"

api() { # METHOD PATH [BODY] [TOKEN]
  curl -sS -X "$1" "$BASE$2" -H "Authorization: Bearer ${4:-$TOKEN}" ${3:+-d "$3"}
}

wait_state() { # EVENT_ID STATE
  local s=""
  for _ in $(seq 1 60); do
    s=$(api GET "/v1/events/$1" | json 'd.get("event",d)["state"]')
    [ "$s" = "$2" ] && { echo "event $1 is $2"; return; }
    sleep 1
  done
  fail "event $1 is $s, expected $2"
}
