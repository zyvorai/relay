#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
REGION="${GCP_REGION:-asia-south1}"
PROJECT_ID="${GCP_PROJECT_ID:-}"
IMAGE_TAG="${IMAGE_TAG:-1.0.0}"
IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/zyvor/relay:${IMAGE_TAG}"

usage() {
  cat <<EOF
Usage: $0 <command>

Commands:
  build-push   Build postgres-tagged image and push to Artifact Registry
  apply        kubectl apply -k k8s/ (requires PROJECT_ID env and configured kubectl)
  validate     Validate k8s YAML and Dockerfile build
  smoke        Run smoke.sh against RELAY_BASE_URL (default in-cluster port-forward)

Environment:
  GCP_PROJECT_ID   Required for build-push and apply placeholder substitution
  GCP_REGION       Artifact Registry region (default asia-south1)
  IMAGE_TAG        Container tag (default 1.0.0)
  RELAY_BASE_URL   Target API for smoke (default http://127.0.0.1:8080)
EOF
}

require_project() {
  if [[ -z "$PROJECT_ID" ]]; then
    echo "GCP_PROJECT_ID is required" >&2
    exit 1
  fi
}

cmd_build_push() {
  require_project
  gcloud auth configure-docker "${REGION}-docker.pkg.dev" --quiet
  docker build --build-arg BUILD_TAGS=postgres -t "$IMAGE" "$ROOT/backend"
  docker push "$IMAGE"
  echo "Pushed $IMAGE"
}

cmd_apply() {
  require_project
  tmp="$(mktemp -d)"
  cp -R "$ROOT/k8s/." "$tmp/"
  rg -l 'PROJECT_ID|REGION' "$tmp" | while read -r f; do
    sed -i '' "s/PROJECT_ID/${PROJECT_ID}/g; s/REGION/${REGION}/g" "$f" 2>/dev/null || \
    sed -i "s/PROJECT_ID/${PROJECT_ID}/g; s/REGION/${REGION}/g" "$f"
  done
  kubectl apply -k "$tmp"
  rm -rf "$tmp"
  echo "Deployed relay to cluster"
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
  BASE="${RELAY_BASE_URL:-http://127.0.0.1:8080}"
  BASE="$BASE" "$ROOT/scripts/smoke.sh"
}

case "${1:-}" in
  build-push) cmd_build_push ;;
  apply) cmd_apply ;;
  validate) cmd_validate ;;
  smoke) cmd_smoke ;;
  *) usage; exit 1 ;;
esac
