# On-prem & edge deployment plan

**Zyvor Relay** targets **on-premise and edge** first. Cloud (GKE/GCP) is optional, not the default product path.

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md) · Step-by-step: [DEPLOYMENT.md](DEPLOYMENT.md)

## Goals

| Goal | Approach |
|------|----------|
| Run without cloud accounts | Memory store or on-prem Postgres |
| Deploy to a farm/edge VM | `scripts/deploy-remote.sh` (SSH + static binary) |
| Deploy with Docker | `docker compose` (+ postgres / gateway profiles) |
| Deploy on private Kubernetes / k3s | `make deploy-edge-k8s` — **Postgres pod + Action Gateway + Relay** |
| Notify without Firebase | Mocks by default; SMTP / SMS / WhatsApp / Slack / Teams |
| Event bus without Pub/Sub | In-process mock bus by default |

## Deployment tiers

```text
1. Laptop / PoV          →  go run / docker compose (memory)
2. Edge VM / site        →  deploy-remote.sh  (memory or LAN Postgres)
3. On-prem k3s (durable) →  deploy-edge-k8s.sh
                            postgres PVC + action-gateway + relay (NodePort)
4. Docker appliance      →  compose --profile postgres[,gateway]
5. Optional cloud        →  infra/gcp/  (not required)
```

## Recommended production PoV path

**k3s full stack** (durable Postgres, wired Action Gateway):

```bash
make deploy-edge-k8s H=<edge-host> U=<user>
# API: http://<edge-host>:30808
# Login: demo / demo  (when RELAY_DEMO=true)
```

What it wires:

| Component | How |
|-----------|-----|
| Postgres | Deployment + PVC; migrations `001` + `002` |
| Action Gateway | hostPath static binary → `:8090` |
| Relay | postgres-tagged binary; `DATABASE_URL` → postgres Service; `RELAY_ACTION_TARGETS` → gateway |
| Ingress | Service `NodePort` **30808** |

## Default runtime contract

```text
RELAY_DEMO=true|false
RELAY_STORAGE=memory|postgres
DATABASE_URL=postgres://relay:…@postgres:5432/relay?sslmode=disable
RELAY_ACTION_TARGETS=farm-controller=http://action-gateway:8090/v1/actions
# Leave GCP_PROJECT_ID / FIREBASE_PROJECT_ID unset for on-prem
```

## Verification

```bash
make verify                              # L0–L7
make deploy-remote H=HOST U=user         # L8 memory edge
make deploy-edge-k8s H=HOST U=user       # L9 postgres k8s + E2E
```

See [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) and [DEPLOYMENT.md](DEPLOYMENT.md).

## Out of primary scope

- GKE / Artifact Registry / Workload Identity as required path  
- Cloud SQL / Firebase as required dependencies  
- Contractual multi-region cloud SLO  

Still required before production guarantees: HA Postgres, cert management, site chaos — [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md).
