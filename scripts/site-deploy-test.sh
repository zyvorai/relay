#!/usr/bin/env bash
# Preview the built site on the test host. Does not touch Relay on :18080.
set -euo pipefail
H="${H:-175.110.122.71}"; U="${U:-sus}"; PORT="${PORT:-18095}"
root="$(cd "$(dirname "$0")/.." && pwd)"
"$root/scripts/build-site.sh"
ssh "$U@$H" "ss -ltn | grep -q ':$PORT ' && echo 'port $PORT busy (ok if previous preview)' || true"
rsync -az --delete "$root/site/dist/" "$U@$H:~/relay-site/"
ssh -n "$U@$H" "[ -f ~/relay-site.pid ] && kill \$(cat ~/relay-site.pid) 2>/dev/null; sleep 0.5; cd ~/relay-site; setsid nohup python3 -m http.server $PORT --bind 0.0.0.0 >/dev/null 2>&1 </dev/null & echo \$! > ~/relay-site.pid; exit 0" >/dev/null 2>&1
sleep 1; curl -fsI "http://$H:$PORT/" | head -1
echo "preview: http://$H:$PORT/"
