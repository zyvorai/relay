# Deployment guide — on-prem & edge

Primary paths: **local**, **edge VM (SSH)**, **Docker Compose**, **private Kubernetes**.  
GCP/GKE is optional only — see [../infra/gcp/README.md](../infra/gcp/README.md).

Strategy overview: [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md).

---

## 1. Local PoV (developer laptop)

```bash
cd backend && go run ./cmd/relay
# API http://localhost:8080  ·  demo / demo

cd frontend && npm start
./scripts/smoke.sh
make verify
```

---

## 2. Edge / on-prem VM (recommended production PoV)

Cross-compile and deploy over SSH (no cloud registry):

```bash
make deploy-remote H=192.168.1.50 U=sus
# or
./scripts/deploy-remote.sh 192.168.1.50 sus --quick --build-local
./scripts/deploy-remote.sh 192.168.1.50 sus --verify-only
```

Installs under `~/.deployments/zyvor-relay-enterprise`, starts Relay on `:8080`, runs smoke + reliability + UX API matrices on the host.

**Edge with local Postgres** (on the same host or LAN):

```bash
# On the edge host after sync, or via SSH:
export RELAY_STORAGE=postgres
export DATABASE_URL='postgres://relay:relay@127.0.0.1:5432/relay?sslmode=disable'
# Apply migrations 001 + 002, then restart bin/relay
```

Login: `demo` / `demo` when `RELAY_DEMO=true`. Set `RELAY_DEMO=false` and configure OIDC for production.

---

## 3. Docker Compose (on-prem appliance)

```bash
# Memory store (fast PoV)
docker compose up -d --build relay

# Postgres-backed (on-prem durable)
docker compose --profile postgres up -d --build postgres relay-postgres
# API on http://localhost:8081
```

Compose applies migrations `001_init.sql` and `002_outbox_inbox.sql` automatically for Postgres.

Optional Action Gateway beside Relay:

```bash
docker compose --profile gateway up -d
```

---

## 4. Private Kubernetes (on-prem / edge cluster)

Vanilla manifests in `k8s/` — no GKE or Artifact Registry required.

```bash
# Build and load image into your cluster/runtime
docker build -t zyvor-relay:1.0.0 --build-arg BUILD_TAGS=postgres ./backend

# Kind example:
kind load docker-image zyvor-relay:1.0.0

# Or push to your private registry and set IMAGE=
export IMAGE=registry.local/zyvor/relay:1.0.0
./scripts/deploy-k8s.sh apply

./scripts/deploy-k8s.sh validate
```

Create secrets from `k8s/secret-example.yaml` (do not commit real values). Leave `GCP_*` / `FIREBASE_*` empty in the ConfigMap for mock bus + mock notify.

Apply ReliabilityPolicy CRD if used:

```bash
kubectl apply -f k8s/crd-reliabilitypolicy.yaml
kubectl apply -f k8s/reliabilitypolicy-fasal.yaml
```

---

## 5. Notification & bus on-prem

| Need | Config |
|------|--------|
| Demo / air-gapped | Defaults (mock FCM/SMS/email) |
| SMTP | `SMTP_ADDR`, `SMTP_FROM`, … |
| SMS / WhatsApp | `SMS_WEBHOOK_URL`, `WHATSAPP_WEBHOOK_URL` |
| Slack / Teams | `SLACK_WEBHOOK_URL`, `TEAMS_WEBHOOK_URL` |
| Event bus | Unset `GCP_PROJECT_ID` → in-process mock bus |

Action side effects: point `RELAY_ACTION_TARGETS` at an on-prem Action Gateway (`backend/cmd/action-gateway`).

---

## 6. Verify after deploy

```bash
BASE=http://EDGE_HOST:8080 ./scripts/smoke.sh
BASE=http://EDGE_HOST:8080 ./scripts/reliability-matrix.sh
BASE=http://EDGE_HOST:8080 ./scripts/ux-api-matrix.sh
make verify-remote H=EDGE_HOST U=user
```

---

## Optional cloud

`infra/gcp/` and legacy GKE helpers are **not** part of the default plan. Use only if a customer explicitly requires GCP Pub/Sub or FCM.
