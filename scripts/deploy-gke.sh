#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: Apache-2.0
# Deprecated alias — use scripts/deploy-k8s.sh for on-prem Kubernetes.
# GCP Artifact Registry push remains available as: $0 build-push (optional cloud only).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cmd="${1:-}"
case "$cmd" in
  build-push)
    REGION="${GCP_REGION:-asia-south1}"
    PROJECT_ID="${GCP_PROJECT_ID:-}"
    IMAGE_TAG="${IMAGE_TAG:-1.0.0}"
    if [[ -z "$PROJECT_ID" ]]; then
      echo "Optional cloud path only. For on-prem use: ./scripts/deploy-k8s.sh build" >&2
      echo "GCP_PROJECT_ID is required for build-push" >&2
      exit 1
    fi
    IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/zyvor/relay:${IMAGE_TAG}"
    gcloud auth configure-docker "${REGION}-docker.pkg.dev" --quiet
    docker build --build-arg BUILD_TAGS=postgres -t "$IMAGE" "$ROOT/backend"
    docker push "$IMAGE"
    echo "Pushed $IMAGE (optional cloud). Prefer deploy-k8s.sh for on-prem."
    ;;
  apply|validate|smoke)
    echo "note: prefer ./scripts/deploy-k8s.sh $cmd (on-prem/edge default)" >&2
    exec "$ROOT/scripts/deploy-k8s.sh" "$@"
    ;;
  *)
    cat <<EOF
Deprecated wrapper. On-prem/edge Kubernetes:

  ./scripts/deploy-k8s.sh build|apply|validate|smoke

Optional GCP only:

  GCP_PROJECT_ID=… $0 build-push

See docs/ON_PREM_EDGE_PLAN.md
EOF
    exit 1
    ;;
esac
