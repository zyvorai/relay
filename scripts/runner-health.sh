#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: Apache-2.0
#
# Health check for the self-hosted CI runner. Read-only: it never changes the
# host or the repo. Run it from a machine with `gh` (authenticated) and ssh
# access to the runner host.
#
#   scripts/runner-health.sh
#   RUNNER_SSH=user@host DISK_WARN=85 scripts/runner-health.sh
#
# Exit status: 0 = healthy (warnings allowed), 1 = at least one check failed.
set -uo pipefail

REPO="${RUNNER_REPO:-zyvorai/relay}"
RUNNER_NAME="${RUNNER_NAME:-dev-relay-ci}"
RUNNER_SSH="${RUNNER_SSH:?set RUNNER_SSH to user@runner-host}"
SERVICE="${RUNNER_SERVICE:-actions.runner.zyvorai-relay.dev-relay-ci.service}"
DISK_WARN="${DISK_WARN:-90}"   # % used on / that triggers a warning
DISK_FAIL="${DISK_FAIL:-95}"   # % used on / that fails the check
STALE_DAYS="${STALE_DAYS:-10}" # a cleanup older than this means the timer is not working

fails=0
ok()   { echo "  ok    $*"; }
warn() { echo "  WARN  $*"; }
bad()  { echo "  FAIL  $*"; fails=$((fails + 1)); }

echo "== GitHub: runner $RUNNER_NAME ($REPO) =="
if r=$(gh api "repos/$REPO/actions/runners" --jq ".runners[] | select(.name==\"$RUNNER_NAME\") | \"\(.status) busy=\(.busy)\"" 2>&1) && [[ -n "$r" ]]; then
  case "$r" in
    online*) ok "$r" ;;
    *)       bad "runner is not online: $r" ;;
  esac
else
  bad "could not read runner from the GitHub API: ${r:-no such runner}"
fi

echo "== Latest CI on main =="
if c=$(gh run list --repo "$REPO" --branch main --workflow CI --limit 1 --json conclusion,status,headSha --jq '.[0] | "\(.status)/\(.conclusion) \(.headSha[0:7])"' 2>&1) && [[ -n "$c" ]]; then
  case "$c" in
    completed/success*) ok "$c" ;;
    in_progress/*|queued/*) ok "running: $c" ;;
    *) bad "latest CI is not green: $c" ;;
  esac
else
  warn "could not read CI runs: $c"
fi

echo "== Host: $RUNNER_SSH =="
if ! out=$(ssh -o BatchMode=yes -o ConnectTimeout=10 "$RUNNER_SSH" "
  echo svc=\$(systemctl is-active '$SERVICE')
  echo disk=\$(df --output=pcent / | tail -1 | tr -dc 0-9)
  echo timer=\$(systemctl is-enabled gha-runner-cleanup.timer 2>/dev/null || echo missing)
  echo next=\$(systemctl show gha-runner-cleanup.timer -p NextElapseUSecRealtime --value 2>/dev/null)
  echo last=\$(systemctl show gha-runner-cleanup.service -p ExecMainExitTimestamp --value 2>/dev/null)
" 2>&1); then
  bad "ssh to the runner host failed: $out"
else
  get() { sed -n "s/^$1=//p" <<<"$out" | head -1; }
  svc=$(get svc); disk=$(get disk); timer=$(get timer); last=$(get last)
  [[ "$svc" == "active" ]] && ok "runner service: active" || bad "runner service: ${svc:-unknown}"
  if [[ -n "$disk" ]]; then
    if   (( disk >= DISK_FAIL )); then bad  "disk / is ${disk}% full (fail at ${DISK_FAIL}%)"
    elif (( disk >= DISK_WARN )); then warn "disk / is ${disk}% full (warn at ${DISK_WARN}%)"
    else ok "disk / is ${disk}% full"; fi
  else
    warn "could not read disk usage"
  fi
  if [[ "$timer" == "enabled" ]]; then
    ok "cleanup timer: enabled (next: $(get next))"
  else
    warn "cleanup timer: ${timer:-unknown} — scratch space will not be cleared automatically"
  fi
  if [[ -n "$last" && "$last" != "n/a" ]]; then
    ts=$(awk '{print $2" "$3}' <<<"$last") # drop weekday and zone; day-level precision is enough
    if last_s=$(date -d "$ts" +%s 2>/dev/null || date -j -f "%Y-%m-%d %H:%M:%S" "$ts" +%s 2>/dev/null); then
      age=$(( ( $(date +%s) - last_s ) / 86400 ))
      (( age > STALE_DAYS )) && warn "last cleanup ran ${age} days ago" || ok "last cleanup ran ${age} day(s) ago"
    else
      ok "last cleanup: $last"
    fi
  else
    warn "cleanup has not run yet"
  fi
fi

echo
if (( fails )); then echo "runner health: $fails check(s) FAILED"; exit 1; fi
echo "runner health: OK"
