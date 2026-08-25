# Zyvor Relay Enterprise

**Kubernetes-native reliability control plane for durable events, acknowledged notifications, idempotent actions and verified outcomes.**

> **Never lose an accepted event. Never knowingly execute a critical side effect twice. Never call an action successful until the expected outcome is verified.**

Runnable Go backend, React Native / Expo operator console, verification suite, GKE manifests, PostgreSQL adapter, GCP Pub/Sub + FCM adapters, Terraform bootstrap, Action Gateway, and remote deploy scripts.

## What is implemented

- Durable event model with tenant-scoped idempotency keys and **transactional outbox / consumer inbox**.
- Explicit state machine: `accepted → notifying → awaiting_ack → acknowledged → action_pending → action_executed → verifying → verified` (plus `escalated` / `failed`).
- Persistent jobs with retry, lease reclaim, and DLQ; critical DLQ marks the event failed.
- Notification router: FCM HTTP v1, SMTP, SMS/WhatsApp webhooks, Slack, Teams, mocks.
- Google OAuth via GKE metadata / Workload Identity (no SA JSON in-cluster).
- Pub/Sub REST publisher + push consumer with inbox claim-after-accept.
- Idempotent action intents; **`cmd/action-gateway`** persists `Idempotency-Key` before side effects.
- Separate verification records and immutable audit timeline.
- Reliability policies + **ReliabilityPolicy CRD** and Fasal sample.
- OIDC exchange + demo sessions (`demo` / `demo`).
- Complete operator UX (Overview, Events, Detail, Policies, Providers, Simulator) — see [docs/UX.md](docs/UX.md).
- GKE: 3 replicas, topology spread, PDB, HPA, probes, non-root, NetworkPolicy.
- Verification suite L0–L8 — see [docs/VERIFICATION_SUITE.md](docs/VERIFICATION_SUITE.md).

## Repository layout

```text
zyvor-relay-enterprise/
├── backend/
│   ├── cmd/relay/                 API + worker
│   ├── cmd/action-gateway/        Effectively-once action edge
│   ├── internal/{action,auth,bus,demo,domain,gateway,httpapi,notify,service,store,workflow}/
│   ├── migrations/001_init.sql, 002_outbox_inbox.sql
│   └── openapi.yaml
├── frontend/                      Expo console + preview.html + tests
├── k8s/                           Manifests + ReliabilityPolicy CRD
├── infra/gcp/                     Terraform
├── scripts/
│   ├── smoke.sh                   Happy-path E2E
│   ├── reliability-matrix.sh      Idempotency + failure scenarios
│   ├── ux-api-matrix.sh           Console API contracts
│   ├── verify-all.sh              L0–L8 orchestrator
│   ├── deploy-remote.sh           SSH deploy (guestkit-style)
│   └── deploy-gke.sh
└── docs/                          Architecture, UX, deploy, verification
```

## Local demo

Requirements: Go 1.23+, Node 22+.

```bash
# Terminal 1 — backend
cd backend && go run ./cmd/relay

# Terminal 2 — console
cd frontend && npm install && npm start   # or: npm run web
```

| | |
|--|--|
| API | http://localhost:8080 |
| Login | `demo` / `demo` |
| Storage | memory (default) |

Set `EXPO_PUBLIC_RELAY_API_URL` if the device cannot reach localhost.

## Verify everything

```bash
make verify                 # L0–L7 local (unit + smoke + matrix + UX API)
make verify-postgres        # also L2 postgres store tests
make verify-remote H=HOST U=USER   # L0–L8 including remote deploy

# Individual layers
make test
make test-postgres
./scripts/smoke.sh
./scripts/reliability-matrix.sh
./scripts/ux-api-matrix.sh
```

Latest run: [TEST_RESULTS.md](TEST_RESULTS.md). Product status: [docs/PRODUCT_CHECKLIST.md](docs/PRODUCT_CHECKLIST.md).

## Remote SSH deploy

```bash
make deploy-remote H=80.79.5.173 U=sus
# or
./scripts/deploy-remote.sh 80.79.5.173 sus --quick --build-local
./scripts/deploy-remote.sh 80.79.5.173 sus --verify-only
```

Cross-compiles `linux/amd64`, syncs sources + binary, starts Relay, runs smoke + reliability + UX API on the host.

## Enterprise OIDC

```text
RELAY_OIDC_ISSUER=https://accounts.google.com
RELAY_OIDC_CLIENT_ID=your-client-id
RELAY_OIDC_ADMIN_GROUPS=relay-admins
RELAY_OIDC_OPERATOR_GROUPS=relay-operators
```

Console shows OIDC token exchange when `enabled: true`. Demo login remains when `RELAY_DEMO=true`.

## Production Postgres

```bash
cd backend
go test -tags postgres ./...
go build -tags postgres -o relay ./cmd/relay
# Apply both migrations
psql "$DATABASE_URL" -f migrations/001_init.sql
psql "$DATABASE_URL" -f migrations/002_outbox_inbox.sql
RELAY_STORAGE=postgres DATABASE_URL='postgres://...' ./relay
```

## GKE / GCP

See [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md). Typical env:

```text
RELAY_DEMO=false
RELAY_STORAGE=postgres
DATABASE_URL=...
GCP_PROJECT_ID=...
GCP_PUBSUB_TOPIC=zyvor-relay-events
FIREBASE_PROJECT_ID=...
```

## Product UX

Five-stage rail everywhere:

```text
ACCEPT ── NOTIFY ── ACK ── ACT ── VERIFY
```

Console surfaces: Overview (integrity + attention), Events (search/filters), Event detail (approve/reject/execute + verification evidence), Policies, Providers, Simulator (+ manual intake). Spec: [docs/UX.md](docs/UX.md). Static catalog: `frontend/preview.html`.

## Reliability semantics

Relay does **not** claim universal end-to-end exactly-once. It provides durable acceptance, duplicate suppression, leased jobs, provider-state recording, business ACK, durable action intents, downstream idempotency keys, explicit verification, and auditability. The Action Gateway must persist the key before physical side effects.

## Failure simulator

1. Critical irrigation — happy path  
2. FCM failure — retry / DLQ path  
3. Verification failure — never marks verified without evidence  
4. Disease risk — alternate critical workflow  

## Before a contractual SLO

Harden Postgres under Cloud SQL, run live GCP chaos in [docs/RELIABILITY_TEST_PLAN.md](docs/RELIABILITY_TEST_PLAN.md), and prove multi-zone failure domains. Architecture: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).
