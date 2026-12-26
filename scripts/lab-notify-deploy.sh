#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Deploy lab notify stack on a remote host: Mailpit (SMTP) + notify catcher (SMS + FCM stub).
# Usage:
#   ./scripts/lab-notify-deploy.sh [HOST] [USER]
# No defaults: pass HOST and USER, or set LAB_HOST and LAB_USER.
set -euo pipefail
HOST="${1:-${LAB_HOST:?set LAB_HOST or pass it as the first argument}}"
USER="${2:-${LAB_USER:?set LAB_USER or pass it as the second argument}}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
REMOTE_DIR="${REMOTE_DIR:-.deployments/lab-notify}"

echo "== lab notify deploy → ${USER}@${HOST}:${REMOTE_DIR} =="
ssh -o BatchMode=yes "${USER}@${HOST}" "mkdir -p ~/${REMOTE_DIR}/.run"
scp -o BatchMode=yes "$ROOT/scripts/lab-notify-catcher.py" "${USER}@${HOST}:~/${REMOTE_DIR}/lab-notify-catcher.py"

ssh -o BatchMode=yes "${USER}@${HOST}" bash -s <<'REMOTE'
set -euo pipefail
cd ~/".deployments/lab-notify"
mkdir -p .run

# Mailpit — SMTP :1025, UI :18025
if ! podman ps --format '{{.Names}}' | grep -qx lab-mailpit; then
  podman rm -f lab-mailpit 2>/dev/null || true
  podman run -d --name lab-mailpit --restart=unless-stopped \
    -p 1025:1025 -p 18025:8025 \
    docker.io/axllent/mailpit:latest
fi
echo "mailpit: $(podman ps --filter name=lab-mailpit --format '{{.Status}}')"

# Notify catcher — :18084
mkdir -p .run
if ! curl -fsS --max-time 1 http://127.0.0.1:18084/healthz >/dev/null 2>&1; then
  pkill -f 'lab-notify-catcher.py' 2>/dev/null || true
  sleep 1
  nohup python3 ./lab-notify-catcher.py > .run/catcher.log 2>&1 &
  echo $! > .run/catcher.pid
  sleep 1
fi
curl -fsS http://127.0.0.1:18084/healthz
echo
curl -fsS http://127.0.0.1:18025/api/v1/info >/dev/null && echo "mailpit UI ok on :18025"
REMOTE

echo "OK: SMTP=1025  Mailpit UI=18025  SMS/FCM catcher=18084"
echo "Configure Revati:"
echo "  SMTP_ADDR=127.0.0.1:1025 SMTP_FROM=revati@lab.local"
echo "  SMS_WEBHOOK_URL=http://127.0.0.1:18084/sms"
echo "  FIREBASE_PROJECT_ID=lab-fasal FCM_BASE_URL=http://127.0.0.1:18084 GOOGLE_TOKEN_URL=http://127.0.0.1:18084/token"
