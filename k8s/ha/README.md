# Example: HA Postgres via CloudNativePG (Patroni-class)

**Not the default edge deploy.** Single-PVC Postgres remains PoV-class.
This optional manifest targets production hardening when the [CloudNativePG](https://cloudnative-pg.io/) operator is installed.

```bash
# Install operator once (cluster admin):
# kubectl apply -f https://raw.githubusercontent.com/cloudnative-pg/cloudnative-pg/release-1.24/releases/cnpg-1.24.0.yaml

kubectl apply -f k8s/ha/cloudnative-pg.example.yaml
# Point Revati DATABASE_URL at the RW service:
# postgres://revati:REVATI_DB_PASSWORD@revati-pg-rw.zyvor-revati.svc:5432/revati?sslmode=require
```

## What you get

| Item | Detail |
|------|--------|
| Instances | 3 (primary + 2 hot standbys; CNPG uses Patroni-style failover) |
| Services | `revati-pg-rw` (writes), `revati-pg-ro` (reads) |
| Storage | 3× PVC (size adjustable) |
| Backups | Optional — configure `.spec.backup` / Barman object store separately |

## Cutover from single Deployment

1. Deploy CNPG cluster; wait until `READY`  
2. `pg_dump` from old pod → restore into CNPG (or logical replication)  
3. Update Revati Secret `DATABASE_URL` → `revati-pg-rw`  
4. Roll Revati Deployment  
5. Decommission `k8s/postgres.yaml` Deployment/PVC when stable  

## Honesty

- This example is **HA within one cluster/site**, not multi-region contractual availability.  
- Operational objectives: [OPERATIONAL_SLO.md](../docs/OPERATIONAL_SLO.md).  
- Default `make deploy-edge-k8s` still uses single Postgres PVC.
