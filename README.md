# Zyvor Relay Enterprise

**Kubernetes-native reliability control plane for durable events, acknowledged notifications, idempotent actions and verified outcomes.**

Relay is built around one rule:

> **Never lose an accepted event. Never knowingly execute a critical side effect twice. Never call an action successful until the expected outcome is verified.**

This repository contains a runnable Go backend, a premium React Native / Expo operator console, tests, GKE manifests, a PostgreSQL production adapter, GCP Pub/Sub + Firebase Cloud Messaging adapters, Terraform bootstrap and a demo failure simulator.

## What is implemented

- Durable event model with tenant-scoped idempotency keys.
- Explicit state machine: `accepted → notifying → awaiting_ack → acknowledged → action_pending → action_executed → verifying → verified`.
- Persistent job abstraction with retry, lease and DLQ semantics.
- Notification router with FCM, SMTP and generic SMS/WhatsApp webhook adapters plus self-contained mocks.
- Google OAuth token acquisition from the GKE metadata server / Workload Identity environment; no service-account JSON is required in-cluster.
- Pub/Sub REST publisher with message attributes and ordering key.
- Acknowledgement and approval APIs.
- Idempotent action intents and downstream `Idempotency-Key` propagation.
- Separate verification records and audit timeline.
- Reliability policies for channel order, ACK windows, escalation, approval and verification.
- Signed demo session tokens (`demo / demo` by default).
- React Native UX with dashboard, event ledger, event detail, policies, provider health and chaos simulator.
- GKE deployment with 3 replicas, topology spread, PDB, HPA, probes, non-root security context and NetworkPolicy.

## Repository

```text
zyvor-relay-enterprise/
├── backend/
│   ├── cmd/relay/                 Go service entrypoint
│   ├── internal/
│   │   ├── action/                Idempotent action execution
│   │   ├── auth/                  Signed demo sessions
│   │   ├── bus/                   Mock + GCP Pub/Sub publisher
│   │   ├── demo/                  Seed data and failure scenarios
│   │   ├── domain/                Reliability domain model
│   │   ├── httpapi/               REST + SSE API
│   │   ├── notify/                FCM / SMTP / webhook / mock providers
│   │   ├── service/               Workflow/job engine
│   │   ├── store/memory/          Self-contained demo store
│   │   └── store/postgres/        Production Postgres adapter (-tags postgres)
│   ├── migrations/                SQL schema
│   └── openapi.yaml
├── frontend/                       React Native / Expo 57 console
│   ├── App.js
│   ├── src/components/
│   ├── src/screens/
│   └── tests/
├── k8s/                            GKE/Kubernetes manifests
├── infra/gcp/                      Terraform Pub/Sub + Workload Identity
├── scripts/smoke.sh                End-to-end control-loop smoke test
└── docs/
```

## Local demo

Requirements: Go 1.23+ and Node 22+.

### 1. Backend

```bash
cd backend
go run ./cmd/relay
```

The default config is intentionally self-contained:

```text
API:      http://localhost:8080
user:     demo
password: demo
storage:  memory
providers: mock FCM/SMS/email/WhatsApp
controller: idempotent mock action target
```

### 2. Verify the backend

```bash
./scripts/smoke.sh
```

The smoke test logs in, creates a critical event, approves it, waits for the action and verification, then proves duplicate event suppression.

### 3. React Native UX

```bash
cd frontend
npm install
npm start
```

For web:

```bash
npm run web
```

If the mobile device cannot reach `localhost`, set:

```bash
EXPO_PUBLIC_RELAY_API_URL=http://YOUR-LAN-IP:8080 npm start
```

## Run the tests

```bash
make test
make test-postgres      # requires Postgres (docker compose or local)
make reliability-matrix # automated must-pass scenarios
make deploy-validate    # k8s YAML + production binary build
```

Backend tests cover signed session validation, event idempotency, action duplicate suppression, leased job reclaim, reliability matrix scenarios, and a full critical event → notification → approval → action → verification control loop. Frontend tests cover reliability-state rendering utilities.

## Enterprise OIDC

Configure OpenID Connect for production login:

```text
RELAY_OIDC_ISSUER=https://accounts.google.com
RELAY_OIDC_CLIENT_ID=your-client-id
RELAY_OIDC_ADMIN_GROUPS=relay-admins
RELAY_OIDC_OPERATOR_GROUPS=relay-operators
```

Exchange an ID token for a Relay session:

```bash
curl -X POST http://localhost:8080/v1/auth/oidc/exchange \
  -H 'content-type: application/json' \
  -d '{"id_token":"..."}'
```

Demo login (`demo / demo`) remains available when `RELAY_DEMO=true`.

## Production Postgres build

The default binary deliberately avoids external dependencies so the demo can build offline. The PostgreSQL adapter is compiled with the `postgres` build tag and uses pgx.

```bash
cd backend
go mod tidy
go test -tags postgres ./...
go build -tags postgres -o relay ./cmd/relay
RELAY_STORAGE=postgres DATABASE_URL='postgres://...' ./relay
```

Apply `backend/migrations/001_init.sql` before starting the production service.

## GKE / GCP mode

Set:

```text
RELAY_DEMO=false
RELAY_STORAGE=postgres
DATABASE_URL=...
GCP_PROJECT_ID=...
GCP_PUBSUB_TOPIC=zyvor-relay-events
FIREBASE_PROJECT_ID=...
```

On GKE, Relay asks the metadata server for a short-lived Google OAuth token. With Workload Identity Federation, the Kubernetes service account can act as the configured Google service account without embedding service-account private keys.

The FCM sender uses the HTTP v1 endpoint and the Pub/Sub publisher uses the v1 publish endpoint. The included Terraform grants the runtime service account Pub/Sub publish access and the Firebase Cloud Messaging API role.

## Product UX

The console intentionally avoids generic infrastructure vanity metrics. It puts reliability evidence first:

- accepted event count and duplicate suppression;
- waiting-for-ACK backlog;
- provider acceptance vs human acknowledgement;
- escalated alerts;
- idempotent action state;
- verification evidence;
- DLQ count;
- complete forensic timeline.

The five-stage visual rail is always the same:

```text
ACCEPT ── NOTIFY ── ACK ── ACT ── VERIFY
```

## Reliability semantics

Relay does **not** claim universal end-to-end exactly-once delivery. That claim is not credible once a workflow crosses a broker, FCM, a mobile device, a person, HTTP and a physical controller.

Relay instead provides:

- durable logical event acceptance;
- event duplicate suppression;
- retryable leased jobs;
- provider-state recording;
- business acknowledgement;
- durable action intents;
- downstream idempotency keys;
- explicit action verification;
- auditability.

For a physical side effect, the downstream Action Gateway/controller must persist and honor the idempotency key before executing the command. That is how Relay turns retry into an effectively-once side effect instead of assuming a network response is proof.

## Failure simulator

The UX exposes four PoV scenarios:

1. **Critical irrigation:** happy path through notification, approval, action and verification.
2. **FCM failure:** provider error causes durable retry and can eventually surface in the DLQ.
3. **Verification failure:** action execution occurs but the expected telemetry is withheld; the event never becomes verified.
4. **Disease risk:** alternate critical workflow using the same reliability contract.

## What remains before a production guarantee

The code is a substantial, runnable product baseline, not a certification claim. Before selling a contractual SLO, harden the Postgres path under real Cloud SQL, add enterprise SSO/RBAC, run the failure matrix in `docs/RELIABILITY_TEST_PLAN.md`, persist idempotency in the downstream Action Gateway, add provider-specific receipt ingestion where available, and run multi-zone/region chaos tests.

That distinction lets Zyvor say **“we have the product and architecture”** today without making reliability claims that have not yet been proven in a customer's failure domains.
