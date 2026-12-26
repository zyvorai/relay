#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# On-prem / private Kubernetes deploy helper (no GCP required).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
source "${ROOT}/scripts/lib/ports.sh"
IMAGE="${IMAGE:-zyvor-relay:1.0.0}"
NAMESPACE="${NAMESPACE:-zyvor-relay}"

usage() {
  cat <<EOF
Usage: $0 <command>

Commands:
  build      Build postgres-tagged image as \$IMAGE (default zyvor-relay:1.0.0)
  apply      kubectl apply -k k8s/ with image substitution
  validate   Parse k8s YAML + build image (or go build if no docker)
  smoke      Run smoke.sh against RELAY_BASE_URL

Environment:
  IMAGE           Container image reference
  RELAY_JWT_SECRET  Token signing key, required for apply
  NAMESPACE       Kubernetes namespace (default zyvor-relay)
  RELAY_BASE_URL  Target for smoke (default http://127.0.0.1:\${RELAY_PORT}, see config/ports.yaml)
EOF
}

cmd_build() {
  docker build --build-arg BUILD_TAGS=postgres -t "$IMAGE" "$ROOT/backend"
  echo "Built $IMAGE"
}

cmd_apply() {
  : "${RELAY_JWT_SECRET:?set RELAY_JWT_SECRET (for example: openssl rand -hex 32)}"
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  cp -R "$ROOT/k8s/." "$tmp/"
  # Replace placeholder cloud image with on-prem IMAGE
  find "$tmp" -type f \( -name '*.yaml' -o -name '*.yml' \) -print0 | while IFS= read -r -d '' f; do
    sed -i.bak \
      -e "s|REGION-docker.pkg.dev/PROJECT_ID/zyvor/relay:1.0.0|${IMAGE}|g" \
      -e "s|zyvor-relay:1.0.0|${IMAGE}|g" \
      "$f" 2>/dev/null || sed -i \
      -e "s|REGION-docker.pkg.dev/PROJECT_ID/zyvor/relay:1.0.0|${IMAGE}|g" \
      -e "s|zyvor-relay:1.0.0|${IMAGE}|g" \
      "$f"
    rm -f "${f}.bak"
  done
  JWT="$RELAY_JWT_SECRET" awk '{i=index($0,"__RELAY_JWT_SECRET__"); if(i) $0=substr($0,1,i-1) ENVIRON["JWT"] substr($0,i+20); print}' "$ROOT/k8s/secret.yaml" >"$tmp/secret.yaml"
  kubectl apply -k "$tmp"
  echo "Applied kustomization to cluster (namespace ${NAMESPACE})"
}

cmd_validate() {
  python3 - <<'PY'
import pathlib, yaml
for path in pathlib.Path("k8s").rglob("*.yaml"):
    with open(path) as f:
        list(yaml.safe_load_all(f))
print("k8s yaml ok")
PY
  if command -v docker >/dev/null 2>&1; then
    docker build --build-arg BUILD_TAGS=postgres -t zyvor-relay:validate "$ROOT/backend"
  else
    echo "docker not found; validating postgres build with go build"
    (cd "$ROOT/backend" && go build -tags postgres -o /tmp/zyvor-relay-validate ./cmd/relay)
  fi
  echo "validate ok"
}

cmd_smoke() {
  BASE="${RELAY_BASE_URL:-http://127.0.0.1:${RELAY_PORT}}"
  BASE="$BASE" "$ROOT/scripts/smoke.sh"
}

case "${1:-}" in
  build) cmd_build ;;
  apply) cmd_apply ;;
  validate) cmd_validate ;;
  smoke) cmd_smoke ;;
  *) usage; exit 1 ;;
esac
