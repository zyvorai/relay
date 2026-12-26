# Atlas storage integration — Zyvor Revati

**Atlas** ([zyvorai/atlas](https://github.com/zyvorai/atlas) sibling `../atlas`) is the Zyvor **storage control plane**.  
Revati stays a **Postgres ledger** (`REVATI_STORAGE=postgres` + `DATABASE_URL`). Atlas provisions and protects the **disk under Postgres** (and optional backup buckets)—it does **not** replace the event/job database.

```text
Revati binary  ──SQL──►  Postgres (events, jobs, evidence jsonb)
                            ▲
                            │ PVC data disk
                     Atlas CreateVolume (policy: database)
                            │
                     optional BackupJob → RGW bucket
```

## What goes where

| Keep in Revati Postgres | Put under Atlas |
|------------------------|-----------------|
| Events, jobs, outbox, DLQ, policies, verification **jsonb** | Block volume for Postgres PVC (`owner.product=revati`) |
| Action Gateway idempotency keys (file) | Optional small RBD PVC instead of `emptyDir` |
| — | Backup/schedule to RGW (`POST /backup-jobs`) |
| — | Optional evidence **export** bucket (URI only in jsonb) |

Do **not** invent `REVATI_STORAGE=atlas` or store control-loop rows in Atlas inventory.

## Prerequisites

- Atlas gateway reachable (`ATLAS_BASE_URL`, lab NodePort **30511** on Ceph deploy)
- Bearer JWT with operator-equivalent role (`product.service.revati` recommended)
- Kubernetes namespace `zyvor-revati` (or override)
- Ceph/Rook StorageClasses Atlas expects (e.g. `zyvor-rbd-prod`)

Env (Revati deploy host / CI secret):

| Var | Purpose |
|-----|---------|
| `ATLAS_BASE_URL` | e.g. `http://atlas-gateway:5110` or `https://atlas.example:30511` |
| `ATLAS_TOKEN` | Bearer JWT |
| `ATLAS_TENANT_ID` | Default `tenant_revati` |
| `ATLAS_REVATI_NS` | Default `zyvor-revati` |
| `ATLAS_VOLUME_NAME` | Default `postgres-data` (must match PVC claim) |
| `ATLAS_SIZE_BYTES` | Default `5368709120` (5 Gi) |

## Provision Postgres data volume

```bash
export ATLAS_BASE_URL=http://127.0.0.1:30511
export ATLAS_TOKEN='…'   # minted: POST /api/atlas/v1/auth/tokens

./scripts/atlas-provision-revati-storage.sh
# Optional: also create backup bucket + trigger one backup job
./scripts/atlas-provision-revati-storage.sh --with-bucket --backup
```

The script calls:

1. `POST /api/atlas/v1/volumes` — `policy: database`, `kind: block`, `owner.product: revati`, `create_pvc: true`
2. Polls `GET /api/atlas/v1/jobs/{id}` until succeeded/failed
3. Optionally `POST /api/atlas/v1/buckets` + `POST /api/atlas/v1/backup-jobs`

Then apply Postgres **without** re-creating a conflicting PVC:

```bash
# Prefer Atlas-created claim postgres-data:
kubectl -n zyvor-revati apply -f k8s/postgres-atlas.example.yaml
# Or strip the PVC from k8s/postgres.yaml and apply Deployment+Service only
```

`DATABASE_URL` and `REVATI_STORAGE=postgres` stay unchanged.

## Backup drill (P1)

Logical dump (always available):

```bash
./scripts/postgres-pvc-backup-example.sh zyvor-revati
```

Volume-level Atlas backup (when provisioned via Atlas):

```bash
ATLAS_VOLUME_ID=vol_… ATLAS_BUCKET_ID=bkt_… \
  ./scripts/postgres-pvc-backup-example.sh --atlas
```

Record RPO/RTO in your site records.

## Ownership / ops

```http
# gRPC ListVolumesByOwner(product=revati) or REST inventory filtered by owner
GET /api/atlas/v1/volumes
```

Owner binding used by the provision script:

```json
{
  "product": "revati",
  "resource_type": "database",
  "resource_id": "postgres-primary",
  "role": "data_disk"
}
```

Registered in Atlas [docs/PRODUCTS.md](../../atlas/docs/PRODUCTS.md) (sibling repo).

## Explicitly out of scope

- Replacing Postgres with Atlas SQLite/inventory  
- Contractual storage SLAs  
- AgentOps PVC (optional same pattern later; not part of Revati production claim)
- **Per-Revati-tenant backup/restore** — `ATLAS_TENANT_ID` above is Atlas's own product-tenant concept (`tenant_revati`), unrelated to a Revati tenant ([MULTI_TENANCY.md](MULTI_TENANCY.md)); this backs up the whole Postgres volume (every Revati tenant's data together), not one Revati tenant independently

## Related

| Doc / script | Role |
|--------------|------|
| [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) | P1 Postgres backup gate |
| [MULTI_TENANCY.md](MULTI_TENANCY.md) | Revati's own tenant concept — not the same as `ATLAS_TENANT_ID` above |
| [../atlas/docs/API.md](../../atlas/docs/API.md) | REST contract |
| [../atlas/docs/PRODUCTS.md](../../atlas/docs/PRODUCTS.md) | Product ownership |
| `scripts/atlas-provision-revati-storage.sh` | Provision + optional backup |
| `k8s/postgres-atlas.example.yaml` | Deploy Postgres on Atlas PVC |
