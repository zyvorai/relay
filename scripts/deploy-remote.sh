#!/usr/bin/env bash
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Copyright 2026 Zyvor AI Labs
# ─────────────────────────────────────────────────────────────
# Zyvor Revati Enterprise — Remote deploy (SSH + rsync)
#
# Profiles:
#   default            Sync → build on remote (or --build-local) → start → smoke + matrix
#   --quick            Same path (skip remote apt/dep install; still builds/restarts)
#   --quick --build-local   Cross-compile linux/amd64 locally, sync sources + binary
#   --verify-only      Smoke + reliability + UX API matrix against an existing deploy
#   --uninstall        Stop process and remove remote deploy dir
#   --prod             Gate on scripts/check-prod-config.sh before touching the
#                       remote at all, and pass REVATI_DEMO/REVATI_STORAGE/
#                       DATABASE_URL/REVATI_ACTION_TARGETS/REVATI_VERIFY_PROBE_URL
#                       through as-set instead of forcing demo/mock defaults.
#                       Without --prod, behavior is unchanged (demo/PoV profile).
#
# Auth: SSH keys (BatchMode). Prefer: ssh-copy-id user@host
#
# Usage:
#   ./scripts/deploy-remote.sh <host> <user> [options]
#   ./scripts/deploy-remote.sh user@host --quick --build-local
#   make deploy-remote H=<host> U=<user>
# ─────────────────────────────────────────────────────────────
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
VERSION="1.0.0"
source "${SCRIPT_DIR}/lib/ports.sh"

QUICK_MODE=false
UNINSTALL=false
VERIFY_ONLY=false
PREFLIGHT_ONLY=false
SKIP_SYNC=false
SKIP_VERIFY=false
BUILD_LOCAL=false
DRY_RUN=false
VERBOSE=false
SKIP_WEBUI=false
PROD_MODE=false
POSITIONAL=()

usage() {
  sed -n '2,24p' "$0" | sed 's/^# \{0,1\}//'
}

while [ $# -gt 0 ]; do
  case "$1" in
    -h|--help)        usage; exit 0 ;;
    --quick)          QUICK_MODE=true; shift ;;
    --uninstall)      UNINSTALL=true; shift ;;
    --verify-only)    VERIFY_ONLY=true; shift ;;
    --preflight-only) PREFLIGHT_ONLY=true; shift ;;
    --skip-sync)      SKIP_SYNC=true; shift ;;
    --skip-verify)    SKIP_VERIFY=true; shift ;;
    --build-local)    BUILD_LOCAL=true; shift ;;
    --skip-webui)     SKIP_WEBUI=true; shift ;;
    --prod)           PROD_MODE=true; shift ;;
    --dry-run)        DRY_RUN=true; shift ;;
    -v|--verbose)     VERBOSE=true; shift ;;
    *)
      POSITIONAL+=("$1")
      shift
      ;;
  esac
done

TARGET_HOST="${POSITIONAL[0]:-}"
TARGET_USER="${POSITIONAL[1]:-${DEPLOY_SSH_USER:-}}"

if [[ -n "${TARGET_HOST}" && "${TARGET_HOST}" == *"@"* ]]; then
  TARGET_USER="${TARGET_HOST%%@*}"
  TARGET_HOST="${TARGET_HOST#*@}"
fi

[[ -n "${TARGET_HOST}" && -n "${TARGET_USER}" ]] || { usage; exit 1; }

REMOTE="${TARGET_USER}@${TARGET_HOST}"
# Prefer host options from ~/.ssh/config (ControlMaster / IdentityFile).
SSH_OPTS=(-o BatchMode=yes -o LogLevel=ERROR)
RSYNC_SSH="ssh -o BatchMode=yes"

_use_color() { [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; }
if _use_color; then
  C_OK=$'\033[32m'; C_FAIL=$'\033[31m'; C_INFO=$'\033[36m'; C_WARN=$'\033[33m'
  C_DIM=$'\033[2m'; C_BOLD=$'\033[1m'; C_RST=$'\033[0m'
else
  C_OK= C_FAIL= C_INFO= C_WARN= C_DIM= C_BOLD= C_RST=
fi

ok()   { echo "${C_OK}  ✅ $*${C_RST}"; }
fail() { echo "${C_FAIL}  ❌ $*${C_RST}" >&2; exit 1; }
info() { echo "${C_INFO}  💡 $*${C_RST}"; }
warn() { echo "${C_WARN}  ⚠️  $*${C_RST}"; }
dry()  { echo "${C_DIM}  👻 $*${C_RST}"; }

# Remote deploys always terminate TLS with a self-signed cert (no plain HTTP).
if [[ "${REVATI_TLS:-true}" != "true" ]]; then
  fail "REVATI_TLS=false is not supported — remote deploy is HTTPS-only (self-signed cert)"
fi
export REVATI_TLS=true

run() {
  if $DRY_RUN; then
    dry "$*"
  else
    "$@"
  fi
}

run_ssh() {
  if $DRY_RUN; then
    dry "ssh ${REMOTE} $*"
  else
    ssh "${SSH_OPTS[@]}" "${REMOTE}" "$@"
  fi
}

REMOTE_DIR=""
resolve_remote_dir() {
  if $DRY_RUN; then
    REMOTE_DIR="\$HOME/.deployments/zyvor-revati-enterprise"
    return 0
  fi
  # A single pre-quoted string, not bare argv — ssh reconstructs multiple
  # bare arguments into one remote command line without preserving local
  # quoting, which expands $DEPLOY_DIR/$HOME too early (against an unset
  # or wrong environment) instead of deferring to the remote `env`/bash -c.
  REMOTE_DIR=$(ssh "${SSH_OPTS[@]}" "${REMOTE}" "env DEPLOY_DIR='${DEPLOY_DIR:-}' bash -c 'echo \${DEPLOY_DIR:-\$HOME/.deployments/zyvor-revati-enterprise}'")
}

cleanup_ssh_master() {
  true
}

print_banner() {
  echo ""
  echo "${C_BOLD}${C_INFO}  ╔══════════════════════════════════════════════════════════╗${C_RST}"
  echo "${C_BOLD}${C_INFO}  ║${C_RST}  🔧 Zyvor Revati Enterprise remote deploy  ${C_DIM}v${VERSION}${C_RST}"
  echo "${C_BOLD}${C_INFO}  ║${C_RST}  🛰️  ${REMOTE}  ·  port ${REVATI_PORT}"
  $DRY_RUN && echo "${C_BOLD}${C_INFO}  ║${C_RST}  👻  DRY-RUN"
  $PROD_MODE && echo "${C_BOLD}${C_INFO}  ║${C_RST}  🔒  --prod"
  echo "${C_BOLD}${C_INFO}  ╚══════════════════════════════════════════════════════════╝${C_RST}"
  echo ""
}

# Gates on scripts/check-prod-config.sh, entirely locally, before we ever SSH
# to the target. Without --prod this is a no-op reminder — deploy-remote.sh's
# default profile is demo/PoV (see start_and_verify_remote).
check_prod_config() {
  if ! $PROD_MODE; then
    warn "Demo/PoV profile — pass --prod to gate production config (scripts/check-prod-config.sh)"
    return 0
  fi
  local scheme="https"
  export REVATI_PUBLIC_BASE_URL="${REVATI_PUBLIC_BASE_URL:-${scheme}://${TARGET_HOST}:${REVATI_PORT}}"
  info "Gating production config (scripts/check-prod-config.sh)"
  REVATI_PROFILE=prod "${SCRIPT_DIR}/check-prod-config.sh" || fail "production config gate failed — see above"
  ok "Production config gate passed"
}

preflight() {
  info "SSH → ${REMOTE}"
  run_ssh 'echo ok' >/dev/null || fail "SSH failed — try: ssh-copy-id ${REMOTE}"
  ok "SSH connected"
  if $DRY_RUN; then return 0; fi
  # Single remote snippet to keep SSH session count low (MaxStartups).
  run_ssh env BUILD_LOCAL="$BUILD_LOCAL" bash <<'REMOTE' || fail "Preflight failed"
set -euo pipefail
echo "  host: $(hostname -f 2>/dev/null || hostname)"
echo "  os:   $(. /etc/os-release 2>/dev/null && echo "$PRETTY_NAME" || uname -s)"
echo "  arch: $(uname -m)"
echo "  mem:  $(free -h 2>/dev/null | awk '/^Mem:/{print $2}' || echo n/a)"
echo "  disk: $(df -h "$HOME" 2>/dev/null | awk 'NR==2{print $4 " free"}' || echo n/a)"
command -v curl >/dev/null && echo "  ✅ curl" || { echo "  ❌ curl missing"; exit 1; }
if [[ "${BUILD_LOCAL}" == "true" ]]; then
  echo "  ⏭️  skip go check (--build-local)"
else
  if command -v go >/dev/null; then
    echo "  ✅ go present"
  else
    echo "  ⚠️  go missing (use --build-local)"
  fi
fi
REMOTE
  ok "Preflight passed"
}

build_webui() {
  info "Build web console (embedded in the revati binary)"
  run "${PROJECT_DIR}/scripts/build-webui.sh"
  ok "Web console ready"
}

build_local_linux() {
  info "Cross-compile linux/amd64 (tags=${BUILD_TAGS:-none})"
  mkdir -p "${PROJECT_DIR}/backend/dist"
  (
    cd "${PROJECT_DIR}/backend"
    if [[ -n "${BUILD_TAGS:-}" ]]; then
      CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags "${BUILD_TAGS}" -trimpath -ldflags='-s -w' -o dist/revati-linux-amd64 ./cmd/revati
    else
      CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o dist/revati-linux-amd64 ./cmd/revati
    fi
  )
  [ -f "${PROJECT_DIR}/backend/dist/revati-linux-amd64" ] || fail "local linux binary missing"
  ok "Built backend/dist/revati-linux-amd64"
}

sync_sources() {
  info "Sync → ${REMOTE}:${REMOTE_DIR}"
  run_ssh "mkdir -p '${REMOTE_DIR}'"
  local -a rsync_args=(-az --delete)
  $VERBOSE && rsync_args+=(--progress)
  rsync_args+=(
    --exclude '.git/'
    --exclude 'frontend/node_modules/'
    --exclude 'frontend/.expo/'
    --exclude 'backend/revati'
    --exclude 'backend/dist/'
    --exclude '.revati-postgres.pid'
    --exclude '*.log'
    --exclude '.run/'
    -e "${RSYNC_SSH}"
    "${PROJECT_DIR}/" "${REMOTE}:${REMOTE_DIR}/"
  )
  run rsync "${rsync_args[@]}"
  ok "Sources synced"
}

sync_binary() {
  info "Sync binary → ${REMOTE}:${REMOTE_DIR}/bin/revati"
  run_ssh "mkdir -p '${REMOTE_DIR}/bin' '${REMOTE_DIR}/scripts'"
  run rsync -az -e "${RSYNC_SSH}" \
    "${PROJECT_DIR}/backend/dist/revati-linux-amd64" \
    "${REMOTE}:${REMOTE_DIR}/bin/revati"
  run rsync -az -e "${RSYNC_SSH}" \
    "${PROJECT_DIR}/scripts/smoke.sh" \
    "${PROJECT_DIR}/scripts/reliability-matrix.sh" \
    "${PROJECT_DIR}/scripts/ux-api-matrix.sh" \
    "${PROJECT_DIR}/scripts/verify-all.sh" \
    "${PROJECT_DIR}/scripts/fasal-scenarios.sh" \
    "${PROJECT_DIR}/scripts/decision-backend-scenarios.sh" \
    "${REMOTE}:${REMOTE_DIR}/scripts/"
  ok "Binary + test scripts synced"
}

build_remote() {
  info "Remote go build (tags=${BUILD_TAGS:-none})"
  run_ssh env REMOTE_DIR="${REMOTE_DIR}" BUILD_TAGS="${BUILD_TAGS:-}" bash <<'REMOTE'
set -euo pipefail
cd "${REMOTE_DIR}/backend"
command -v go >/dev/null || { echo "go not installed; re-run with --build-local" >&2; exit 1; }
mkdir -p ../bin
# Prefer offline module cache; allow download if needed
export GOPROXY="${GOPROXY:-https://proxy.golang.org,direct}"
export GOSUMDB="${GOSUMDB:-sum.golang.org}"
# BUILD_TAGS=postgres required when REVATI_STORAGE=postgres (store is behind //go:build postgres).
TAGS="${BUILD_TAGS:-}"
if [[ -n "$TAGS" ]]; then
  go build -tags "$TAGS" -trimpath -ldflags='-s -w' -o ../bin/revati ./cmd/revati
else
  go build -trimpath -ldflags='-s -w' -o ../bin/revati ./cmd/revati
fi
chmod +x ../bin/revati
./../bin/revati -h >/dev/null 2>&1 || true
echo "Built: $(ls -lh ../bin/revati | awk '{print $5}') tags=${TAGS:-none}"
REMOTE
  ok "Remote binary ready"
}

start_and_verify_remote() {
  info "Start revati (TLS) + run smoke/matrix on :${REVATI_PORT}"
  run_ssh env REMOTE_DIR="${REMOTE_DIR}" REVATI_PORT="${REVATI_PORT}" SKIP_VERIFY="$SKIP_VERIFY" \
    REVATI_TLS="${REVATI_TLS:-true}" TARGET_HOST="${TARGET_HOST}" \
    REVATI_FORGE_BASE_URL="${REVATI_FORGE_BASE_URL:-}" REVATI_FORGE_API_KEY="${REVATI_FORGE_API_KEY:-}" \
    REVATI_OIDC_ISSUER="${REVATI_OIDC_ISSUER:-}" REVATI_OIDC_CLIENT_ID="${REVATI_OIDC_CLIENT_ID:-}" \
    REVATI_OIDC_REDIRECT_URI="${REVATI_OIDC_REDIRECT_URI:-}" REVATI_OIDC_ROLE_CLAIM="${REVATI_OIDC_ROLE_CLAIM:-}" \
    REVATI_OIDC_ADMIN_GROUPS="${REVATI_OIDC_ADMIN_GROUPS:-}" REVATI_OIDC_OPERATOR_GROUPS="${REVATI_OIDC_OPERATOR_GROUPS:-}" \
    PROD_MODE="$PROD_MODE" REVATI_DEMO="${REVATI_DEMO:-}" REVATI_JWT_SECRET="${REVATI_JWT_SECRET:-}" \
    REVATI_TENANT="${REVATI_TENANT:-}" \
    REVATI_SUPERADMIN_USER="${REVATI_SUPERADMIN_USER:-}" REVATI_SUPERADMIN_PASSWORD="${REVATI_SUPERADMIN_PASSWORD:-}" \
    REVATI_LOGIN_RATE_LIMIT="${REVATI_LOGIN_RATE_LIMIT:-}" REVATI_EVENT_RATE_LIMIT="${REVATI_EVENT_RATE_LIMIT:-}" \
    REVATI_STORAGE="${REVATI_STORAGE:-}" DATABASE_URL="${DATABASE_URL:-}" \
    REVATI_ACTION_TARGETS="${REVATI_ACTION_TARGETS:-}" REVATI_VERIFY_PROBE_URL="${REVATI_VERIFY_PROBE_URL:-}" \
    REVATI_PUBLIC_BASE_URL="${REVATI_PUBLIC_BASE_URL:-}" \
    SMTP_ADDR="${SMTP_ADDR:-}" SMTP_FROM="${SMTP_FROM:-}" SMTP_USER="${SMTP_USER:-}" SMTP_PASSWORD="${SMTP_PASSWORD:-}" \
    SMS_WEBHOOK_URL="${SMS_WEBHOOK_URL:-}" WHATSAPP_WEBHOOK_URL="${WHATSAPP_WEBHOOK_URL:-}" \
    FIREBASE_PROJECT_ID="${FIREBASE_PROJECT_ID:-}" FCM_BASE_URL="${FCM_BASE_URL:-}" GOOGLE_TOKEN_URL="${GOOGLE_TOKEN_URL:-}" \
    bash <<'REMOTE'
set -euo pipefail
cd "${REMOTE_DIR}"
mkdir -p .run
if [[ -f .run/revati.pid ]]; then
  old=$(cat .run/revati.pid 2>/dev/null || true)
  if [[ -n "${old}" ]]; then
    kill "${old}" 2>/dev/null || true
    sleep 1
    kill -9 "${old}" 2>/dev/null || true
  fi
fi
pkill -f "${REMOTE_DIR}/bin/revati" 2>/dev/null || true
sleep 1

if [[ "${PROD_MODE:-false}" == "true" ]]; then
  # check-prod-config.sh already gated these locally before we ever SSHed —
  # respect what the caller set instead of overwriting with demo/mock values.
  export REVATI_DEMO="${REVATI_DEMO:-false}"
  export REVATI_STORAGE="${REVATI_STORAGE:-postgres}"
  [[ -n "${DATABASE_URL:-}" ]] && export DATABASE_URL
  [[ -n "${REVATI_ACTION_TARGETS:-}" ]] && export REVATI_ACTION_TARGETS
  [[ -n "${REVATI_VERIFY_PROBE_URL:-}" ]] && export REVATI_VERIFY_PROBE_URL
else
  export REVATI_DEMO=true
  export REVATI_DEMO_USER=demo
  export REVATI_DEMO_PASSWORD=demo
  # Allow PoV/demo deploys to opt into postgres + real action targets via env.
  export REVATI_STORAGE="${REVATI_STORAGE:-memory}"
  if [[ "${REVATI_STORAGE}" == "postgres" ]]; then
    [[ -n "${DATABASE_URL:-}" ]] || { echo "DATABASE_URL required when REVATI_STORAGE=postgres" >&2; exit 1; }
    export DATABASE_URL
  fi
  if [[ -n "${REVATI_ACTION_TARGETS:-}" ]]; then
    export REVATI_ACTION_TARGETS
  else
    export REVATI_ACTION_TARGETS='farm-controller=mock://farm-controller'
  fi
  [[ -n "${REVATI_VERIFY_PROBE_URL:-}" ]] && export REVATI_VERIFY_PROBE_URL
  # PoV/demo deploys seed one tenant so demo login and smoke tests work out of the box.
  export REVATI_TENANT="${REVATI_TENANT:-fasal-demo}"
fi
# No published fallback: without REVATI_JWT_SECRET each deploy gets a random signing key.
export REVATI_JWT_SECRET="${REVATI_JWT_SECRET:-$(openssl rand -hex 32)}"
export REVATI_ADDR=":${REVATI_PORT}"
# Prod: leave REVATI_TENANT as-set (may be empty for superadmin-only boot).
if [[ "${PROD_MODE:-false}" == "true" ]]; then
  export REVATI_TENANT="${REVATI_TENANT:-}"
fi

# TLS — always on for remote deploy (self-signed, reused across redeploys).
SCHEME="https"
CURL_TLS_OPT=(-k)
mkdir -p .run/tls
if [[ ! -f .run/tls/cert.pem || ! -f .run/tls/key.pem ]]; then
  openssl req -x509 -newkey rsa:2048 -sha256 -days 3650 -nodes \
    -keyout .run/tls/key.pem -out .run/tls/cert.pem \
    -subj "/CN=${TARGET_HOST}/O=Zyvor Revati" \
    -addext "subjectAltName=DNS:${TARGET_HOST},IP:${TARGET_HOST}" \
    2>&1 | grep -v '^writing\|^Generating' || true
  echo "Generated self-signed TLS cert (.run/tls/cert.pem, 3650d)"
else
  echo "Reusing existing TLS cert (.run/tls/cert.pem)"
fi
export REVATI_TLS_CERT="${REMOTE_DIR}/.run/tls/cert.pem"
export REVATI_TLS_KEY="${REMOTE_DIR}/.run/tls/key.pem"
export REVATI_PUBLIC_BASE_URL="${REVATI_PUBLIC_BASE_URL:-${SCHEME}://127.0.0.1:${REVATI_PORT}}"
# Optional Forge Decision Records (pass through from deploy host env)
if [[ -n "${REVATI_FORGE_BASE_URL:-}" ]]; then
  export REVATI_FORGE_BASE_URL
  export REVATI_FORGE_API_KEY="${REVATI_FORGE_API_KEY:-}"
fi
# Optional multi-tenant superadmin + rate-limit tuning (pass through from deploy host env)
[[ -n "${REVATI_SUPERADMIN_USER:-}" ]] && export REVATI_SUPERADMIN_USER
[[ -n "${REVATI_SUPERADMIN_PASSWORD:-}" ]] && export REVATI_SUPERADMIN_PASSWORD
[[ -n "${REVATI_LOGIN_RATE_LIMIT:-}" ]] && export REVATI_LOGIN_RATE_LIMIT
[[ -n "${REVATI_EVENT_RATE_LIMIT:-}" ]] && export REVATI_EVENT_RATE_LIMIT
# Optional enterprise OIDC (pass through from deploy host env)
if [[ -n "${REVATI_OIDC_ISSUER:-}" ]]; then
  export REVATI_OIDC_ISSUER
  export REVATI_OIDC_CLIENT_ID="${REVATI_OIDC_CLIENT_ID:-}"
  export REVATI_OIDC_REDIRECT_URI="${REVATI_OIDC_REDIRECT_URI:-}"
  export REVATI_OIDC_ROLE_CLAIM="${REVATI_OIDC_ROLE_CLAIM:-}"
  export REVATI_OIDC_ADMIN_GROUPS="${REVATI_OIDC_ADMIN_GROUPS:-}"
  export REVATI_OIDC_OPERATOR_GROUPS="${REVATI_OIDC_OPERATOR_GROUPS:-}"
fi
# Optional live notify (lab Mailpit / SMS webhook / FCM stub or real Firebase)
[[ -n "${SMTP_ADDR:-}" ]] && export SMTP_ADDR
[[ -n "${SMTP_FROM:-}" ]] && export SMTP_FROM
[[ -n "${SMTP_USER:-}" ]] && export SMTP_USER
[[ -n "${SMTP_PASSWORD:-}" ]] && export SMTP_PASSWORD
[[ -n "${SMS_WEBHOOK_URL:-}" ]] && export SMS_WEBHOOK_URL
[[ -n "${WHATSAPP_WEBHOOK_URL:-}" ]] && export WHATSAPP_WEBHOOK_URL
[[ -n "${FIREBASE_PROJECT_ID:-}" ]] && export FIREBASE_PROJECT_ID
[[ -n "${FCM_BASE_URL:-}" ]] && export FCM_BASE_URL
[[ -n "${GOOGLE_TOKEN_URL:-}" ]] && export GOOGLE_TOKEN_URL

nohup "${REMOTE_DIR}/bin/revati" > .run/revati.log 2>&1 &
echo $! > .run/revati.pid
ok=0
for _ in $(seq 1 30); do
  if curl "${CURL_TLS_OPT[@]}" -sf --max-time 2 "${SCHEME}://127.0.0.1:${REVATI_PORT}/healthz" >/dev/null 2>&1; then ok=1; break; fi
  sleep 0.5
done
if [[ "${ok}" -ne 1 ]]; then
  echo "revati failed to become healthy" >&2
  tail -80 .run/revati.log >&2 || true
  exit 1
fi
curl "${CURL_TLS_OPT[@]}" -sf --max-time 2 "${SCHEME}://127.0.0.1:${REVATI_PORT}/healthz"; echo
curl "${CURL_TLS_OPT[@]}" -sf --max-time 2 "${SCHEME}://127.0.0.1:${REVATI_PORT}/readyz"; echo
echo "pid=$(cat .run/revati.pid)"

if [[ "${SKIP_VERIFY}" == "true" ]]; then
  exit 0
fi

chmod +x scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh 2>/dev/null || true
export BASE="${SCHEME}://127.0.0.1:${REVATI_PORT}"
export REVATI_TLS_INSECURE=1
./scripts/smoke.sh
./scripts/reliability-matrix.sh
./scripts/ux-api-matrix.sh
REMOTE
  ok "Revati up; remote smoke + matrix + UX API finished"
}

do_uninstall() {
  info "Uninstall on ${REMOTE}"
  run_ssh env REMOTE_DIR="${REMOTE_DIR}" REVATI_PORT="${REVATI_PORT}" bash <<'REMOTE'
set -euo pipefail
if [[ -f "${REMOTE_DIR}/.run/revati.pid" ]]; then
  pid=$(cat "${REMOTE_DIR}/.run/revati.pid" 2>/dev/null || true)
  [[ -n "${pid}" ]] && kill "${pid}" 2>/dev/null || true
fi
pkill -f "${REMOTE_DIR}/bin/revati" 2>/dev/null || true
if command -v fuser >/dev/null 2>&1; then
  fuser -k "${REVATI_PORT}/tcp" 2>/dev/null || true
fi
rm -rf "${REMOTE_DIR}"
echo "Removed ${REMOTE_DIR}"
REMOTE
  ok "Uninstalled"
}

print_summary() {
  echo ""
  echo "${C_OK}${C_BOLD}  ╔══════════════════════════════════════════════════════════╗${C_RST}"
  echo "${C_OK}${C_BOLD}  ║${C_RST}  🎉  Deploy complete — ${REMOTE}              ${C_OK}${C_BOLD}║${C_RST}"
  echo "${C_OK}${C_BOLD}  ╚══════════════════════════════════════════════════════════╝${C_RST}"
  echo ""
  local scheme="https" curl_k="-k "
  echo "  📁  Remote     ${REMOTE_DIR}"
  echo "  🔗  ssh ${REMOTE}"
  echo "  🌐  curl ${curl_k}${scheme}://${TARGET_HOST}:${REVATI_PORT}/healthz"
  echo "  🩺  ssh ${REMOTE} \"BASE=${scheme}://127.0.0.1:${REVATI_PORT} REVATI_TLS_INSECURE=1 ${REMOTE_DIR}/scripts/smoke.sh\""
  echo "  🔐  Login: demo / demo"
  echo "  🔏  Self-signed cert — browsers/curl need -k or an imported CA"
  echo ""
}

main() {
  print_banner
  check_prod_config
  trap cleanup_ssh_master EXIT
  resolve_remote_dir
  preflight

  if $PREFLIGHT_ONLY; then
    ok "Preflight-only complete"
    exit 0
  fi

  if $UNINSTALL; then
    do_uninstall
    exit 0
  fi

  if $VERIFY_ONLY; then
    start_and_verify_remote
    print_summary
    exit 0
  fi

  $SKIP_WEBUI || build_webui

  if $BUILD_LOCAL; then
    build_local_linux
    if ! $SKIP_SYNC; then
      # Sources first so remote keeps scripts/docs; binary overlays bin/revati.
      sync_sources
      sync_binary
    fi
  else
    if ! $SKIP_SYNC; then
      sync_sources
    fi
    build_remote
  fi

  start_and_verify_remote
  print_summary
}

main "$@"
