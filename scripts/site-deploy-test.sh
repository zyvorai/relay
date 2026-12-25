#!/usr/bin/env bash
# Preview the built site on the test host. Does not touch Relay on :18080.
#
#   scripts/site-deploy-test.sh        build, rsync, (re)start the preview server
#   scripts/site-deploy-test.sh stop   stop the preview server
#
# The server is located by its listening port (not a pidfile). It is only
# replaced/stopped when the listener is our own `python3 -m http.server PORT`
# serving ~/relay-site; any other process on the port aborts the run.
set -euo pipefail
H="${H:?set H to the preview host}"; U="${U:?set U to the SSH user}"; PORT="${PORT:-18095}"
cmd="${1:-deploy}"
root="$(cd "$(dirname "$0")/.." && pwd)"

# Remote logic runs from stdin so no process command line contains the
# patterns being searched for.
remote() { # $1 = stop|start
  ssh -n "$U@$H" true  # fail fast on connectivity/auth
  ssh "$U@$H" bash -s -- "$PORT" "$1" <<'REMOTE'
set -u
port="$1"; action="$2"
dir="$HOME/relay-site"

listener_pid() {
  ss -ltnpH "sport = :$port" 2>/dev/null | grep -o 'pid=[0-9]*' | head -1 | cut -d= -f2
}

port_listening() { [ -n "$(ss -ltnH "sport = :$port" 2>/dev/null)" ]; }

stop_ours() {
  pid="$(listener_pid)"
  if [ -z "$pid" ]; then
    # Listening but owner not visible (another user's process): not ours.
    if port_listening; then
      echo "port $port is in use by a process I cannot inspect; refusing to touch it" >&2; exit 3
    fi
    return 0
  fi
  cmdline="$(tr '\0' ' ' < "/proc/$pid/cmdline" 2>/dev/null || true)"
  cwd="$(readlink "/proc/$pid/cwd" 2>/dev/null || true)"
  case "$cmdline" in
    "python3 -m http.server $port "*) ;;
    *) echo "port $port is held by another process (pid $pid: $cmdline); refusing to touch it" >&2; exit 3 ;;
  esac
  if [ "$cwd" != "$dir" ]; then
    echo "http.server on $port is serving $cwd, not $dir; refusing to touch it" >&2; exit 3
  fi
  kill "$pid"
  for _ in 1 2 3 4 5 6 7 8 9 10; do port_listening || return 0; sleep 0.3; done
  echo "pid $pid did not exit" >&2; exit 4
}

stop_ours
if [ "$action" = "stop" ]; then echo "preview stopped (port $port free)"; exit 0; fi

cd "$dir"
setsid nohup python3 -m http.server "$port" --bind 0.0.0.0 >/dev/null 2>&1 </dev/null &
for _ in 1 2 3 4 5 6 7 8 9 10; do [ -n "$(listener_pid)" ] && exit 0; sleep 0.3; done
echo "server did not start on $port" >&2; exit 5
REMOTE
}

if [ "$cmd" = "stop" ]; then
  remote stop
  exit 0
fi

"$root/scripts/build-site.sh"
rsync -az --delete "$root/site/dist/" "$U@$H:~/relay-site/"
remote start
curl -fsI --max-time 10 "http://$H:$PORT/" | head -1
echo "preview: http://$H:$PORT/"
