# Zyvor Relay Enterprise

**On-prem and edge reliability control plane** for durable events, acknowledged notifications, idempotent actions and verified outcomes.

> **Never lose an accepted event. Never knowingly execute a critical side effect twice. Never call an action successful until the expected outcome is verified.**

Designed to run **without GCP**: laptop PoV, farm/edge VMs, Docker appliances, and private Kubernetes. Cloud Pub/Sub/FCM adapters exist only as optional integrations.

## Deployment (primary)

| Tier | How |
|------|-----|
| Laptop | `go run ./cmd/relay` + Expo console |
| Edge VM | `make deploy-remote H=HOST U=user` |
| Docker | `docker compose up -d --build relay` |
| On-prem K8s | `./scripts/deploy-k8s.sh build && ./scripts/deploy-k8s.sh apply` |

Full plan: [docs/ON_PREM_EDGE_PLAN.md](docs/ON_PREM_EDGE_PLAN.md) · Guide: [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)

## What is implemented

- Durable events, transactional outbox / inbox, leased jobs + DLQ  
- State machine: Accept → Notify → Ack → Act → Verify (`escalated` / `failed`)  
- Notify: mocks by default; SMTP, SMS/WhatsApp, Slack, Teams webhooks  
- Bus: in-process mock by default (optional GCP Pub/Sub if configured)  
- **`cmd/action-gateway`** — persist Idempotency-Key before side effects  
- Postgres or memory store; OIDC + demo login  
- Operator UX — [docs/UX.md](docs/UX.md)  
- Verification suite L0–L8 — [docs/VERIFICATION_SUITE.md](docs/VERIFICATION_SUITE.md)  

## Quick start

```bash
cd backend && go run ./cmd/relay
# http://localhost:8080  ·  demo / demo

cd frontend && npm install && npm start
make verify
```

### Edge deploy

```bash
make deploy-remote H=192.168.1.50 U=sus
curl http://192.168.1.50:8080/healthz
```

### Docker (on-prem)

```bash
docker compose up -d --build relay
docker compose --profile postgres up -d --build postgres relay-postgres
docker compose --profile gateway up -d --build action-gateway
```

## Verify

```bash
make verify
make verify-remote H=EDGE_HOST U=user
./scripts/smoke.sh
./scripts/reliability-matrix.sh
./scripts/ux-api-matrix.sh
```

Results: [TEST_RESULTS.md](TEST_RESULTS.md) · Checklist: [docs/PRODUCT_CHECKLIST.md](docs/PRODUCT_CHECKLIST.md)

## Layout

```text
backend/cmd/relay, action-gateway
frontend/          Expo console
k8s/               Private Kubernetes (no cloud IAM required)
scripts/           smoke, matrix, verify-all, deploy-remote, deploy-k8s
docs/              Architecture, UX, on-prem plan, deployment
infra/gcp/         Optional only — not the default path
docker-compose.yml On-prem appliance profiles
```

## Reliability

Relay does not claim universal exactly-once across humans and radios. It provides durable acceptance, duplicate suppression, leased jobs, provider recording, ACK, durable intents, downstream idempotency, verification, and audit. Architecture: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).
