#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# On-prem / private Kubernetes deploy helper (no GCP required).
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
source "${ROOT}/scripts/lib/ports.sh"
IMAGE="${IMAGE:-zyvor-revati:1.0.0}"
NAMESPACE="${NAMESPACE:-zyvor-revati}"

usage() {
  cat <<EOF
Usage: $0 <command>

Commands:
  build      Build postgres-tagged image as \$IMAGE (default zyvor-revati:1.0.0)
  apply      kubectl apply -k k8s/ with image substitution
  validate   Parse k8s YAML + build image (or go build if no docker)
  smoke      Run smoke.sh against REVATI_BASE_URL

Environment:
  IMAGE           Container image reference
  REVATI_JWT_SECRET  Token signing key, required for apply
  NAMESPACE       Kubernetes namespace (default zyvor-revati)
  OVERLAY         Optional: "edge" for one replica on NodePort 30808
  REVATI_BASE_URL  Target for smoke (default http://127.0.0.1:\${REVATI_PORT}, see config/ports.yaml)
EOF
}

cmd_build() {
  docker build --build-arg BUILD_TAGS=postgres -t "$IMAGE" "$ROOT/backend"
  echo "Built $IMAGE"
}

cmd_apply() {
  : "${REVATI_JWT_SECRET:?set REVATI_JWT_SECRET (for example: openssl rand -hex 32)}"
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  mkdir -p "$tmp/k8s" "$tmp/deploy"
  cp -R "$ROOT/k8s/." "$tmp/k8s/"
  cp -R "$ROOT/deploy/k8s-edge" "$tmp/deploy/"
  # Replace placeholder cloud image with on-prem IMAGE
  find "$tmp" -type f \( -name '*.yaml' -o -name '*.yml' \) -print0 | while IFS= read -r -d '' f; do
    sed -i.bak \
      -e "s|REGION-docker.pkg.dev/PROJECT_ID/zyvor/revati:1.0.0|${IMAGE}|g" \
      -e "s|zyvor-revati:1.0.0|${IMAGE}|g" \
      "$f" 2>/dev/null || sed -i \
      -e "s|REGION-docker.pkg.dev/PROJECT_ID/zyvor/revati:1.0.0|${IMAGE}|g" \
      -e "s|zyvor-revati:1.0.0|${IMAGE}|g" \
      "$f"
    rm -f "${f}.bak"
  done
  JWT="$REVATI_JWT_SECRET" awk '{i=index($0,"__REVATI_JWT_SECRET__"); if(i) $0=substr($0,1,i-1) ENVIRON["JWT"] substr($0,i+20); print}' "$ROOT/k8s/secret.yaml" >"$tmp/k8s/secret.yaml"
  # Two things the manifests need before they can be applied: the schema that
  # Postgres loads on first start, and the policy CRD.
  kubectl apply -f "$ROOT/k8s/namespace.yaml"
  kubectl -n "$NAMESPACE" create configmap postgres-init \
    --from-file="$ROOT/backend/migrations/" --dry-run=client -o yaml | kubectl apply -f -
  kubectl apply -f "$ROOT/k8s/crd-reliabilitypolicy.yaml"
  kubectl wait --for=condition=established --timeout=60s crd/reliabilitypolicies.revati.zyvor.dev
  local target="$tmp/k8s"
  [[ "${OVERLAY:-}" == "edge" ]] && target="$tmp/deploy/k8s-edge"
  kubectl apply -k "$target"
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
    docker build --build-arg BUILD_TAGS=postgres -t zyvor-revati:validate "$ROOT/backend"
  else
    echo "docker not found; validating postgres build with go build"
    (cd "$ROOT/backend" && go build -tags postgres -o /tmp/zyvor-revati-validate ./cmd/revati)
  fi
  echo "validate ok"
}

cmd_smoke() {
  BASE="${REVATI_BASE_URL:-http://127.0.0.1:${REVATI_PORT}}"
  BASE="$BASE" "$ROOT/scripts/smoke.sh"
}

case "${1:-}" in
  build) cmd_build ;;
  apply) cmd_apply ;;
  validate) cmd_validate ;;
  smoke) cmd_smoke ;;
  *) usage; exit 1 ;;
esac
