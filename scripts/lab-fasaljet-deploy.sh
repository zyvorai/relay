#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Deploy fasaljet-adapter stub on the lab (:18091) for Act + Verify probes.
# Stub mode — no customer FasalJet credentials required.
#
# Usage: ./scripts/lab-fasaljet-deploy.sh [HOST] [USER]
set -euo pipefail
HOST="${1:-${LAB_HOST:?set LAB_HOST or pass it as the first argument}}"
USER="${2:-${LAB_USER:?set LAB_USER or pass it as the second argument}}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
REMOTE_DIR="${REMOTE_DIR:-.deployments/fasaljet-adapter}"
ADDR="${FASALJET_STUB_ADDR:-:18091}"

echo "== fasaljet-adapter deploy → ${USER}@${HOST}:${REMOTE_DIR} ${ADDR} =="
cd "$ROOT/examples/fasaljet-adapter"
mkdir -p "$ROOT/bin"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$ROOT/bin/fasaljet-adapter-linux-amd64" .

ssh -o BatchMode=yes "${USER}@${HOST}" "mkdir -p ~/${REMOTE_DIR}/{bin,.run}"
scp -o BatchMode=yes "$ROOT/bin/fasaljet-adapter-linux-amd64" "${USER}@${HOST}:/tmp/fasaljet-adapter.new"

ssh -o BatchMode=yes "${USER}@${HOST}" bash -s <<REMOTE
set -euo pipefail
cd ~/${REMOTE_DIR}
pkill -f '/.deployments/fasaljet-adapter/bin/fasaljet' || true
sleep 1
mv -f /tmp/fasaljet-adapter.new ./bin/fasaljet-adapter
chmod +x ./bin/fasaljet-adapter
export FASALJET_MODE=stub
export FASALJET_STUB_ADDR=${ADDR}
nohup ./bin/fasaljet-adapter > .run/adapter.log 2>&1 &
echo \$! > .run/adapter.pid
sleep 1
curl -fsS http://127.0.0.1:18091/healthz
echo
curl -fsS http://127.0.0.1:18091/v1/telemetry/A4
echo
REMOTE

echo "OK: fasaljet-adapter http://${HOST}:18091"
echo "Point Revati:"
echo "  REVATI_ACTION_TARGETS=farm-controller=http://127.0.0.1:18091/v1/actions"
echo "  REVATI_VERIFY_PROBE_URL=http://127.0.0.1:18091/v1/telemetry/A4"
