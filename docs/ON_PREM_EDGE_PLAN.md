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
| Postgres | Deployment + PVC; migrations `001`–`004` |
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

# Optional — Forge-assisted decisions (policy decision_backend=forge)
# RELAY_FORGE_BASE_URL=http://<forge-gateway>:8000
# RELAY_FORGE_API_KEY=…

# Worker pools (multi-queue async notify)
# RELAY_NOTIFY_WORKERS=4
# RELAY_ESCALATE_WORKERS=2
# RELAY_ACTION_WORKERS=2
# RELAY_OUTBOX_WORKERS=1
# RELAY_JOB_BATCH_SIZE=20

# Production — TLS + probe verify + non-demo auth
# RELAY_DEMO=false
# RELAY_PUBLIC_BASE_URL=https://relay.example.farm
# RELAY_VERIFY_PROBE_URL=http://telemetry/…
# RELAY_OIDC_ISSUER=… RELAY_OIDC_CLIENT_ID=…
# ./scripts/check-prod-config.sh
# k8s/ingress-tls.example.yaml · k8s/prometheus-rules.yaml
```

### Standalone vs Forge-assisted decisions

| Mode | When | What happens on approve |
|------|------|-------------------------|
| **Standalone (native)** | Default; Forge not required | Relay ack `approve` → Action Gateway → verify |
| **Forge-assisted** | Policy `decision_backend=forge` + Forge URL | Relay opens a Decision Record; human researches and freezes/attests in Forge; only Approved → Act |

Both modes keep Accept → Notify → Ack → Act → Verify. See [ARCHITECTURE.md](ARCHITECTURE.md).

Postgres migrations: `001`–`004` (`004` adds `decision_backend` on policies).
## Verification

```bash
make verify                              # L0–L7
make deploy-remote H=HOST U=user         # L8 memory edge
make deploy-edge-k8s H=HOST U=user       # L9 postgres k8s + E2E
```

See [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) and [DEPLOYMENT.md](DEPLOYMENT.md).

## Observability

Apply [k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml) for DLQ growth, outbox lag, job/notify failures, **notify job backlog** (`relay_jobs_pending`), and action-path errors (breaker/gateway). Scrape Relay `/metrics`.

Worker pools: `RELAY_NOTIFY_WORKERS` / `RELAY_ESCALATE_WORKERS` / `RELAY_ACTION_WORKERS` / `RELAY_OUTBOX_WORKERS` — [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume).

## Out of primary scope

- GKE / Artifact Registry / Workload Identity as required path  
- Cloud SQL / Firebase as required dependencies  
- Contractual multi-region cloud SLO  

Still required before production guarantees: HA Postgres, cert management, site chaos — [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md).

## Offline operation and migration

- **Uplink down?** Run `relay-agent` next to the devices: it accepts events on local disk, keeps them through restarts and power loss, and delivers each exactly once when the link returns. See [EDGE_OFFLINE.md](EDGE_OFFLINE.md).
- **Coming from AWS IoT Events** (end of support 20 May 2026)? `relayctl import aws-iot-events` converts detector and alarm models to Relay policies and reports what could not be translated. See [AWS_IOT_EVENTS_MIGRATION.md](AWS_IOT_EVENTS_MIGRATION.md).
