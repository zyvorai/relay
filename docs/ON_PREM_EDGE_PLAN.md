# On-prem & edge deployment plan

Zyvor Relay targets **on-premise and edge** first. Cloud (GKE/GCP) adapters remain in the codebase as optional integrations, not the default product path.

## Goals

| Goal | Approach |
|------|----------|
| Run without cloud accounts | Memory store or local/on-prem Postgres |
| Deploy to a farm/edge VM | `scripts/deploy-remote.sh` (SSH + binary) |
| Deploy with Docker | `docker compose` (API + optional Postgres) |
| Deploy on private Kubernetes | Vanilla `k8s/` manifests + `scripts/deploy-k8s.sh` |
| Notify without Firebase | Mock providers by default; SMTP / SMS / WhatsApp / Slack / Teams webhooks |
| Event bus without Pub/Sub | In-process mock bus by default |

## Deployment tiers

```text
1. Laptop / PoV     →  go run / docker compose (memory)
2. Edge VM / site   →  deploy-remote.sh  (single binary, memory or local Postgres)
3. On-prem cluster  →  docker compose --profile postgres  OR  k8s/ + local registry
4. Optional cloud   →  infra/gcp/  (not required; see docs there)
```

## Default runtime contract

```text
RELAY_DEMO=true|false
RELAY_STORAGE=memory|postgres
DATABASE_URL=…                 # only when postgres
RELAY_ACTION_TARGETS=farm-controller=http://action-gateway:8081/v1/actions
# Leave GCP_PROJECT_ID / FIREBASE_PROJECT_ID unset for on-prem
```

## Verification (on-prem)

```bash
make verify                          # L0–L7 local
make deploy-remote H=EDGE_HOST U=user
make verify-remote H=EDGE_HOST U=user
```

See [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) and [DEPLOYMENT.md](DEPLOYMENT.md).

## Out of primary scope

- GKE / Artifact Registry / Workload Identity as required path  
- Cloud SQL / Firebase as required dependencies  
- Contractual multi-region cloud SLO  

Hardening still required for production edge: HA Postgres, certificate management, and site-level chaos — [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md).
