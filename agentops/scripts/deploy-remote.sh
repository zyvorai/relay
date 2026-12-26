#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Deploy AgentOps POC to a remote host (Go build on remote; plain HTTP).
# Usage: ./scripts/deploy-remote.sh HOST USER [PORT]
set -euo pipefail

HOST="${1:?host required}"
USER="${2:?user required}"
PORT="${3:-18090}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
REMOTE_DIR="${REMOTE_DIR:-.deployments/agentops}"
API_TOKEN="${API_TOKEN:-agentops-demo}"

echo "Deploying agentops → ${USER}@${HOST}:${REMOTE_DIR} port=${PORT}"

ssh -o BatchMode=yes "${USER}@${HOST}" "mkdir -p ~/${REMOTE_DIR}"

# Exclude only the built binary at repo root — not cmd/agentops/
rsync -az --delete \
  --exclude '/agentops' \
  --exclude 'data/' \
  --exclude '.git/' \
  --exclude '.DS_Store' \
  "${ROOT}/" "${USER}@${HOST}:${REMOTE_DIR}/"

ssh -o BatchMode=yes "${USER}@${HOST}" bash -s <<EOF
set -euo pipefail
cd ~/${REMOTE_DIR}
mkdir -p data .run
go build -o bin/agentops ./cmd/agentops
# stop previous
if [[ -f .run/agentops.pid ]]; then
  kill "\$(cat .run/agentops.pid)" 2>/dev/null || true
  rm -f .run/agentops.pid
fi
pkill -f "${REMOTE_DIR}/bin/agentops" 2>/dev/null || true
sleep 1
export LISTEN_ADDR=":${PORT}"
export STATE_PATH="\$(pwd)/data/state.json"
export DOMAIN_PACK="\$(pwd)/domain-packs/generic.json"
export SKILLS_DIR="\$(pwd)/skills"
export CONNECTORS_PATH="\$(pwd)/configs/connectors.json"
export SCHEDULES_PATH="\$(pwd)/configs/schedules.json"
export AUTONOMY_LEVEL="1"
export AUTO_ANALYZE="false"
export API_TOKEN="${API_TOKEN}"
export ALLOWED_WEBHOOK_HOSTS=""
nohup ./bin/agentops > .run/agentops.log 2>&1 &
echo \$! > .run/agentops.pid
sleep 1
curl -sf "http://127.0.0.1:${PORT}/healthz"
echo
curl -sf "http://127.0.0.1:${PORT}/readyz"
echo
echo "pid=\$(cat .run/agentops.pid)"
EOF

echo
echo "Deployed: http://${HOST}:${PORT}/"
echo "Auth:     Authorization: Bearer ${API_TOKEN}"
echo "Health:   curl -s http://${HOST}:${PORT}/healthz"
echo "Demo:     API_TOKEN=${API_TOKEN} BASE=http://${HOST}:${PORT} ./scripts/demo.sh"
