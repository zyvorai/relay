#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: Apache-2.0
# Example Postgres PVC / volume backup drill for edge k3s (PoV → production hardening).
# Does NOT claim HA. Run on the node that can reach the cluster.
#
# Usage:
#   ./scripts/postgres-pvc-backup-example.sh [namespace] [out-dir]
#   ./scripts/postgres-pvc-backup-example.sh --atlas   # also Atlas volume backup-job
#       requires ATLAS_BASE_URL ATLAS_TOKEN ATLAS_VOLUME_ID ATLAS_BUCKET_ID
#
# Atlas path: docs/ATLAS_STORAGE.md · scripts/atlas-provision-relay-storage.sh
set -euo pipefail

DO_ATLAS=0
ARGS=()
for a in "$@"; do
  case "$a" in
    --atlas) DO_ATLAS=1 ;;
    -h|--help)
      echo "Usage: $0 [namespace] [out-dir] [--atlas]"
      exit 0
      ;;
    *) ARGS+=("$a") ;;
  esac
done
NS=${ARGS[0]:-zyvor-relay}
OUT=${ARGS[1]:-./relay-pg-backup-$(date -u +%Y%m%dT%H%M%SZ)}
mkdir -p "$OUT"

echo "== Postgres backup example ns=$NS out=$OUT =="
echo "Requires: kubectl, cluster access, postgres pod labeled app=postgres (edge stack)."

POD=$(kubectl -n "$NS" get pods -l app=postgres -o jsonpath='{.items[0].metadata.name}' 2>/dev/null || true)
if [[ -z "$POD" ]]; then
  POD=$(kubectl -n "$NS" get pods -o name 2>/dev/null | grep -i postgres | head -1 | sed 's|pod/||' || true)
fi
if [[ -z "$POD" ]]; then
  echo "No postgres pod found in $NS — adjust label or run manually:" >&2
  echo "  kubectl -n $NS exec -i deploy/postgres -- pg_dump -U relay relay > dump.sql" >&2
  exit 1
fi

echo "Using pod=$POD"
kubectl -n "$NS" exec "$POD" -- pg_dump -U relay relay > "$OUT/relay.dump.sql"
kubectl -n "$NS" get pvc -o yaml > "$OUT/pvc.yaml" || true
kubectl -n "$NS" get deploy,sts,svc,cm,secret -o yaml > "$OUT/workloads.yaml" || true
echo "PASS: wrote $OUT/relay.dump.sql"
echo "Restore sketch: kubectl exec -i $POD -- psql -U relay relay < $OUT/relay.dump.sql"

if [[ "$DO_ATLAS" -eq 1 ]]; then
  : "${ATLAS_BASE_URL:?ATLAS_BASE_URL required with --atlas}"
  : "${ATLAS_TOKEN:?ATLAS_TOKEN required with --atlas}"
  : "${ATLAS_VOLUME_ID:?ATLAS_VOLUME_ID required with --atlas}"
  : "${ATLAS_BUCKET_ID:?ATLAS_BUCKET_ID required with --atlas}"
  echo "== Atlas volume backup-job (mode=data) =="
  ATLAS_VOLUME_ID="$ATLAS_VOLUME_ID" ATLAS_BUCKET_ID="$ATLAS_BUCKET_ID" \
    ATLAS_BASE_URL="$ATLAS_BASE_URL" ATLAS_TOKEN="$ATLAS_TOKEN" \
    "$(cd "$(dirname "$0")" && pwd)/atlas-provision-relay-storage.sh" --backup
  echo "PASS: Atlas backup requested — see docs/ATLAS_STORAGE.md"
fi

echo "See docs/RELIABILITY_TEST_PLAN.md (PVC backup / restore drill)."
