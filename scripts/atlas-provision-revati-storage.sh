#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Provision Revati Postgres data volume (and optional backup bucket) via Atlas.
# Revati app storage remains Postgres — Atlas only owns the PVC / backups.
#
# Usage:
#   ATLAS_BASE_URL=http://127.0.0.1:30511 ATLAS_TOKEN=… \
#     ./scripts/atlas-provision-revati-storage.sh [--with-bucket] [--backup] [--dry-run]
#
# See docs/ATLAS_STORAGE.md
set -euo pipefail

BASE="${ATLAS_BASE_URL:?set ATLAS_BASE_URL}"
TOKEN="${ATLAS_TOKEN:?set ATLAS_TOKEN}"
TENANT="${ATLAS_TENANT_ID:-tenant_revati}"
NS="${ATLAS_REVATI_NS:-zyvor-revati}"
VOL_NAME="${ATLAS_VOLUME_NAME:-postgres-data}"
SIZE="${ATLAS_SIZE_BYTES:-5368709120}"
BUCKET_NAME="${ATLAS_BUCKET_NAME:-revati-pg-backups}"
API="${BASE%/}/api/atlas/v1"

WITH_BUCKET=0
DO_BACKUP=0
DRY=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --with-bucket) WITH_BUCKET=1; shift ;;
    --backup) DO_BACKUP=1; WITH_BUCKET=1; shift ;;
    --dry-run) DRY=1; shift ;;
    -h|--help)
      echo "Usage: ATLAS_BASE_URL=… ATLAS_TOKEN=… $0 [--with-bucket] [--backup] [--dry-run]"
      exit 0
      ;;
    *) echo "unknown arg: $1" >&2; exit 2 ;;
  esac
done

auth=(-H "Authorization: Bearer ${TOKEN}" -H "Content-Type: application/json")

wait_job() {
  local job_id="$1"
  local i state
  for i in $(seq 1 90); do
    local body
    body=$(curl -fsS "${auth[@]}" "${API}/jobs/${job_id}")
    state=$(printf '%s' "$body" | sed -n 's/.*"state"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -1)
    echo "  job ${job_id} state=${state:-?} (${i})"
    case "${state:-}" in
      succeeded) return 0 ;;
      failed|cancelled)
        echo "$body" >&2
        return 1
        ;;
    esac
    sleep 2
  done
  echo "timeout waiting for job $job_id" >&2
  return 1
}

extract() {
  # fragile but dependency-free JSON peek: extract first "key":"value"
  local key="$1" json="$2"
  printf '%s' "$json" | sed -n "s/.*\"${key}\"[[:space:]]*:[[:space:]]*\"\\([^\"]*\\)\".*/\\1/p" | head -1
}

VOL_BODY=$(cat <<EOF
{
  "tenant_id": "${TENANT}",
  "name": "${VOL_NAME}",
  "size_bytes": ${SIZE},
  "kind": "block",
  "policy": "database",
  "owner": {
    "product": "revati",
    "resource_type": "database",
    "resource_id": "postgres-primary",
    "role": "data_disk"
  },
  "kubernetes": {
    "namespace": "${NS}",
    "create_pvc": true
  }
}
EOF
)

echo "== Atlas provision Revati Postgres volume =="
echo "  base=$BASE tenant=$TENANT ns=$NS name=$VOL_NAME size=$SIZE"

SKIP_VOLUME=0
if [[ "$DO_BACKUP" -eq 1 && -n "${ATLAS_VOLUME_ID:-}" && -n "${ATLAS_BUCKET_ID:-}" && "$WITH_BUCKET" -eq 1 ]]; then
  # Invoked as backup-only (e.g. postgres-pvc-backup-example.sh --atlas)
  if [[ "${ATLAS_PROVISION_VOLUME:-0}" != "1" ]]; then
    SKIP_VOLUME=1
    WITH_BUCKET=0
    echo "  mode=backup-only volume_id=$ATLAS_VOLUME_ID bucket_id=$ATLAS_BUCKET_ID"
  fi
fi

VOL_ID="${ATLAS_VOLUME_ID:-}"
BUCKET_ID="${ATLAS_BUCKET_ID:-}"

if [[ "$SKIP_VOLUME" -eq 0 ]]; then
  if [[ "$DRY" -eq 1 ]]; then
    echo "--dry-run volume body:"
    echo "$VOL_BODY"
  else
    RESP=$(curl -fsS -X POST "${auth[@]}" -d "$VOL_BODY" "${API}/volumes")
    echo "$RESP"
    JOB=$(extract job_id "$RESP")
    VOL_ID=$(extract volume_id "$RESP")
    [[ -n "$JOB" ]] || { echo "no job_id in response" >&2; exit 1; }
    wait_job "$JOB"
    echo "OK: volume_id=${VOL_ID:-unknown} pvc=${VOL_NAME} ns=${NS}"
    echo "Next: kubectl -n ${NS} apply -f k8s/postgres-atlas.example.yaml"
    [[ -n "$VOL_ID" ]] && echo "export ATLAS_VOLUME_ID=${VOL_ID}"
  fi
fi

if [[ "$WITH_BUCKET" -eq 1 ]]; then
  BKT_BODY=$(cat <<EOF
{
  "name": "${BUCKET_NAME}",
  "namespace": "${NS}",
  "storage_class": "zyvor-rgw-bucket",
  "max_objects": 10000,
  "max_size": "50G"
}
EOF
)
  echo "== Create backup bucket ${BUCKET_NAME} =="
  if [[ "$DRY" -eq 1 ]]; then
    echo "$BKT_BODY"
  else
    RESP=$(curl -fsS -X POST "${auth[@]}" -d "$BKT_BODY" "${API}/buckets")
    echo "$RESP"
    JOB=$(extract job_id "$RESP")
    BUCKET_ID=$(extract bucket_id "$RESP")
    [[ -n "$JOB" ]] && wait_job "$JOB"
    echo "OK: bucket_id=${BUCKET_ID:-unknown}"
    [[ -n "$BUCKET_ID" ]] && echo "export ATLAS_BUCKET_ID=${BUCKET_ID}"
  fi
fi

if [[ "$DO_BACKUP" -eq 1 ]]; then
  VOL_ID="${ATLAS_VOLUME_ID:-${VOL_ID:-}}"
  BUCKET_ID="${ATLAS_BUCKET_ID:-${BUCKET_ID:-}}"
  if [[ "$DRY" -eq 1 ]]; then
    VOL_ID="${VOL_ID:-vol_PLACEHOLDER}"
    BUCKET_ID="${BUCKET_ID:-bkt_PLACEHOLDER}"
  elif [[ -z "$VOL_ID" || -z "$BUCKET_ID" ]]; then
    echo "FAIL: --backup needs volume_id and bucket_id (set ATLAS_VOLUME_ID / ATLAS_BUCKET_ID)" >&2
    exit 1
  fi
  BAK_BODY=$(cat <<EOF
{
  "volume_id": "${VOL_ID}",
  "bucket_id": "${BUCKET_ID}",
  "mode": "data",
  "keep": 7,
  "max_age_secs": 0
}
EOF
)
  echo "== Trigger Atlas backup-job =="
  if [[ "$DRY" -eq 1 ]]; then
    echo "$BAK_BODY"
  else
    RESP=$(curl -fsS -X POST "${auth[@]}" -d "$BAK_BODY" "${API}/backup-jobs")
    echo "$RESP"
    JOB=$(extract job_id "$RESP")
    [[ -n "$JOB" ]] && wait_job "$JOB"
    echo "OK: Atlas volume backup completed (see GET ${API}/backups?volume_id=${VOL_ID})"
  fi
fi
