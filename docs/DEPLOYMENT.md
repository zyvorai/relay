# Deployment guide — Zyvor Relay (on-prem & edge)

**Product:** Zyvor Relay · **Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

Primary paths: **local**, **edge VM (SSH)**, **Docker Compose**, **k3s full stack (Postgres + gateway + Relay)**.  
GCP/GKE is optional only — [../infra/gcp/README.md](../infra/gcp/README.md).

Strategy: [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md).

Every port below (`8443`, `30808`, `8090`, `5432`, `8081`) is a default, not a
fixed value — the canonical list lives in
[`config/ports.yaml`](../config/ports.yaml). Change a value there to change
the default everywhere; `RELAY_PORT` / `RELAY_NODEPORT` /
`ACTION_GATEWAY_PORT` / `POSTGRES_PORT` / `RELAY_POSTGRES_COMPOSE_PORT` env
vars still override it per-invocation.

---

## 1. Local PoV (developer laptop)

```bash
cd backend && RELAY_TENANT=fasal-edge go run ./cmd/relay
# API http://localhost:8080  ·  demo / demo
# RELAY_TENANT is required: unset, the tenant registry is empty and every
# login (including demo / demo) fails with "invalid credentials".

cd frontend && npm start   # or: npm run web
./scripts/smoke.sh
make verify
```

Memory store by default. No cloud credentials required.

---

## 2. Edge / on-prem VM (single binary)

Cross-compile and deploy over SSH (no container registry):

```bash
make deploy-remote H=192.168.1.50 U=operator
# equivalent:
./scripts/deploy-remote.sh 192.168.1.50 operator --quick --build-local
./scripts/deploy-remote.sh 192.168.1.50 operator --verify-only
```

- Installs under `~/.deployments/zyvor-relay-enterprise` (legacy path name; see [NAMING.md](NAMING.md)), or `$DEPLOY_DIR` if set. **Each deploy is single-instance per directory**: every run kills any relay process already using that directory's `bin/relay` path before starting the new one, regardless of port. Two configs meant to run concurrently on the same host (e.g. a memory-store demo and an OIDC/Postgres posture) need distinct `DEPLOY_DIR`s — otherwise redeploying one silently kills the other:
  ```bash
  DEPLOY_DIR=/home/operator/.deployments/zyvor-relay-demo \
    RELAY_PORT=8443 ./scripts/deploy-remote.sh <host> operator --quick --build-local
  ```
- **Builds and embeds the operator console first** — `deploy-remote.sh` runs `scripts/build-webui.sh`
  (Expo web export into `backend/internal/webui/dist/`) before syncing, so the deployed binary serves
  the full web console at `/`, not just the JSON API. Run `scripts/build-webui.sh` manually if you need
  to refresh the embedded console without a full redeploy. Visual tokens: [UX.md](UX.md).
- Starts Relay on `:8443` (memory store by default)
- **HTTPS only** — remote deploy always terminates TLS with a self-signed cert
  (`RELAY_TLS_CERT`/`RELAY_TLS_KEY`, see `backend/cmd/relay/main.go`), no reverse proxy.
  `deploy-remote.sh` generates a cert under `.run/tls/` on first deploy and reuses it;
  plain HTTP is not supported on remote deploy. Use `curl -k` / accept the browser warning
  unless you import the cert.
- Runs smoke + reliability + UX API on the host

**Optional LAN Postgres** on the same host:

```bash
export RELAY_STORAGE=postgres
export DATABASE_URL='postgres://relay:relay@127.0.0.1:5432/relay?sslmode=disable'
# Apply backend/migrations/001–010, then restart bin/relay
```

Login: `demo` / `demo` when `RELAY_DEMO=true`. For production / lab prod set `RELAY_DEMO=false` and configure OIDC (`scripts/lib/auth.sh` for automation).

**Zyvor reference lab (production posture):**

```bash
# Notify stack (Mailpit SMTP + SMS/FCM catcher)
./scripts/lab-notify-deploy.sh

# Prod-profile deploy with OIDC + live notify (see config/lab-fasal-demo.env.example)
RELAY_PORT=18080 BUILD_TAGS=postgres \
  RELAY_DEMO=false RELAY_STORAGE=postgres \
  DATABASE_URL='postgres://relay:relay@127.0.0.1:15432/relay?sslmode=disable' \
  RELAY_PUBLIC_BASE_URL='https://<ephemeral-ip>:18080' \
  RELAY_VERIFY_PROBE_URL='http://127.0.0.1:18083/healthz' \
  RELAY_ACTION_TARGETS='farm-controller=http://127.0.0.1:18083/v1/actions' \
  RELAY_OIDC_ISSUER='http://auth.<ephemeral-ip>.nip.io:30591/realms/relay-chrome' \
  RELAY_OIDC_CLIENT_ID=zyvor-relay \
  RELAY_OIDC_REDIRECT_URI='https://<ephemeral-ip>:18080/' \
  RELAY_OIDC_ADMIN_GROUPS=relay-admins RELAY_OIDC_OPERATOR_GROUPS=relay-operators \
  SMTP_ADDR=127.0.0.1:1025 SMTP_FROM=relay@lab.local \
  SMS_WEBHOOK_URL=http://127.0.0.1:18084/sms \
  FIREBASE_PROJECT_ID=lab-fasal FCM_BASE_URL=http://127.0.0.1:18084 \
  GOOGLE_TOKEN_URL=http://127.0.0.1:18084/token \
  ./scripts/deploy-remote.sh <ephemeral-ip> operator --quick --build-local --prod

./scripts/lab-prod-all.sh   # full verification PASS=10 target
```

Console: `https://<ephemeral-ip>:18080` (OIDC `app-admin` / `operator`) · Mailpit UI `http://<ephemeral-ip>:18025` · fasaljet-adapter Act/Verify `http://<ephemeral-ip>:18091` · relay-edge farm domain `http://<ephemeral-ip>:18086` (sibling [relay-edge](https://github.com/zyvorai/relay-edge)).

Lab Act/Verify + gateway auth:

```bash
./scripts/lab-fasaljet-deploy.sh
./scripts/lab-wire-act-verify.sh   # Settings → :18091 + GATEWAY_AUTH_TOKEN
# token at /tmp/lab-gateway.token — scripts auto-load it
```

**Production config gate** (fail closed):

```bash
RELAY_PROFILE=prod \
  RELAY_DEMO=false \
  RELAY_JWT_SECRET='…long secret…' \
  RELAY_STORAGE=postgres \
  DATABASE_URL='postgres://…' \
  RELAY_PUBLIC_BASE_URL='https://relay.example.farm' \
  RELAY_ACTION_TARGETS='farm-controller=http://action-gateway:8090/v1/actions' \
  RELAY_VERIFY_PROBE_URL='http://telemetry/…' \
  ./scripts/check-prod-config.sh
```

TLS Ingress example: [k8s/ingress-tls.example.yaml](../k8s/ingress-tls.example.yaml).  
Alerts: [k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml).  
Release posture: [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · full P0/P1 checklist: [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) · template: [config/customer.env.example](../config/customer.env.example).

### OIDC (production IdP — required by prod gate)

| Env | Purpose |
|-----|---------|
| `RELAY_OIDC_ISSUER` | e.g. `https://keycloak.example/realms/farm` (**required** for `RELAY_PROFILE=prod`) |
| `RELAY_OIDC_CLIENT_ID` | Confidential/public client id (**required**) |
| `RELAY_OIDC_CLIENT_SECRET` | Optional; required for confidential clients |
| `RELAY_OIDC_REDIRECT_URI` | Console origin HTTPS exact match (**required** for prod) — enables browser PKCE login |
| `RELAY_OIDC_SCOPES` | Default `openid profile email` |
| `RELAY_OIDC_ROLE_CLAIM` | Default `groups` |
| `RELAY_OIDC_ADMIN_GROUPS` / `RELAY_OIDC_OPERATOR_GROUPS` | Comma-separated group names (**required** for prod) |

API: `GET /v1/auth/oidc/config` · `POST /v1/auth/oidc/callback` (code + PKCE) · `POST /v1/auth/oidc/exchange` (paste ID token). Fixture JWKS unit tests cover verify without a live IdP.

### Live notify (demo=false)

| Env | Purpose |
|-----|---------|
| `SMTP_ADDR` / `SMTP_FROM` | Email channel (lab: Mailpit `127.0.0.1:1025`) |
| `SMS_WEBHOOK_URL` | SMS webhook POST (lab: `http://127.0.0.1:18084/sms`) |
| `FIREBASE_PROJECT_ID` | FCM project id |
| `FCM_BASE_URL` | Optional — override Google FCM host for lab stub (`http://127.0.0.1:18084`) |
| `GOOGLE_TOKEN_URL` | Optional — token metadata URL for lab stub |

Deploy helpers: `scripts/lab-notify-deploy.sh` · evidence: [TEST_RESULTS.md](../TEST_RESULTS.md).

### Verification probe (production)

| Env / field | Purpose |
|-------------|---------|
| `RELAY_VERIFY_PROBE_URL` | **Required** when `RELAY_PROFILE=prod` (`check-prod-config.sh` fail-closed) |
| Event `data.verification_probe` | Per-event `{url, method?, json_path?, expect?}` |

Unset in demo → delay-based verify (PoV only). Production must not claim verified without telemetry.

### Worker pools (async notify at volume)

Accept is sync; notify/act/verify are durable jobs. Separate pools prevent slow SMS from blocking act/verify — [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume).

| Env | Default | Pool |
|-----|---------|------|
| `RELAY_NOTIFY_WORKERS` | `4` | `publish_event`, `notify_initial` |
| `RELAY_ESCALATE_WORKERS` | `2` | `ack_timeout` |
| `RELAY_ACTION_WORKERS` | `2` | `execute_action`, `auto_verify`, `poll_forge_decision` |
| `RELAY_OUTBOX_WORKERS` | `1` | transactional outbox drain |
| `RELAY_JOB_BATCH_SIZE` | `20` | jobs claimed per tick per worker |
| `RELAY_WORKER_INTERVAL` | `750ms` | claim interval |

Per-channel: one `notify_initial` job per policy channel. Critical/high severity get earlier `run_at` than bulk advisories.

```bash
COUNT=200 BASE=http://EDGE_HOST:18080 ./scripts/notify-flood.sh
```

Metrics: `relay_jobs_pending{kind="notify_initial"}` (alert in `k8s/prometheus-rules.yaml`).

---

## 3. Docker Compose (on-prem appliance)

```bash
# Memory store (fast PoV) — :8443
docker compose up -d --build relay

# Postgres-backed — API :8081
docker compose --profile postgres up -d --build postgres relay-postgres

# Action Gateway — :8090
docker compose --profile gateway up -d --build action-gateway
```

Compose mounts migrations `001`–`004` into Postgres init.  
Point Relay at the gateway with:

`RELAY_ACTION_TARGETS=farm-controller=http://action-gateway:8090/v1/actions`

---

## 4. k3s / private Kubernetes (recommended durable edge)

Full stack: **Postgres pod + Action Gateway + Relay**, E2E verified automatically:

```bash
make deploy-edge-k8s H=<ephemeral-ip> U=operator
```

| Step | Detail |
|------|--------|
| Build | Cross-compile `linux/amd64` with `-tags postgres` + action-gateway |
| Sync | rsync to `~/.deployments/zyvor-relay-enterprise` |
| Apply | `k8s/` manifests (namespace, secret, configmap, postgres PVC, gateway, relay) |
| Wire | `DATABASE_URL` → `postgres.zyvor-relay.svc:5432`; actions → `action-gateway:8090` |
| Expose | Service type NodePort **30808** |
| Test | smoke + reliability-matrix + ux-api-matrix against `http://HOST:30808` |

Manual / overlay apply (advanced):

```bash
kubectl apply -k k8s/overlays/edge
# or scripts/deploy-k8s.sh validate|build|apply for image-based clusters
```

Manifests of note:

- `k8s/postgres.yaml` — Deployment, Service, PVC  
- `k8s/action-gateway.yaml` — gateway Deployment + Service  
- `k8s/secret.yaml` — `DATABASE_URL`, JWT (demo values; replace for production)  
- `k8s/configmap.yaml` — on-prem defaults, no cloud IDs  
- `k8s/overlays/edge/` — 1 replica, NodePort 30808, migration ConfigMap  
- `k8s/ingress-tls.example.yaml` — Ingress + cert-manager TLS (production)  
- `k8s/prometheus-rules.yaml` — DLQ / outbox / job / **notify backlog** / action alerts  

NetworkPolicy is optional on edge (`APPLY_NETPOL=1`); some clusters have admission webhooks that block NetPol apply.

---

## 5. Notification & bus on-prem

| Need | Config |
|------|--------|
| Demo / air-gapped | Defaults (mock providers) |
| SMTP | `SMTP_ADDR`, `SMTP_FROM`, … |
| SMS / WhatsApp | `SMS_WEBHOOK_URL`, `WHATSAPP_WEBHOOK_URL` |
| Slack / Teams | `SLACK_WEBHOOK_URL`, `TEAMS_WEBHOOK_URL` |
| ntfy | `NTFY_URL` (base URL; channel `ntfy`, recipient = topic) |
| Event bus | Unset `GCP_PROJECT_ID` → in-process mock |
| High notify volume | Scale `RELAY_NOTIFY_WORKERS`; flood check `scripts/notify-flood.sh` |
| Alertmanager / OnCall feed | [examples/alertmanager-webhook](../examples/alertmanager-webhook) |

Notify is **async** (job queues), not inline in Accept. See [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume).

---

## 6. Verify after deploy

```bash
# Memory edge (:8443)
BASE=http://EDGE_HOST:8443 ./scripts/smoke.sh
BASE=http://EDGE_HOST:8443 ./scripts/reliability-matrix.sh
BASE=http://EDGE_HOST:8443 ./scripts/ux-api-matrix.sh
COUNT=100 BASE=http://EDGE_HOST:8443 ./scripts/notify-flood.sh

# k3s Postgres stack (:30808)
BASE=http://EDGE_HOST:30808 ./scripts/smoke.sh
BASE=http://EDGE_HOST:30808 ./scripts/reliability-matrix.sh
BASE=http://EDGE_HOST:30808 ./scripts/ux-api-matrix.sh

make verify
make verify-remote H=EDGE_HOST U=user
```

---

## Optional cloud

`infra/gcp/` and `scripts/deploy-gke.sh` are **not** the default path. Use only if a customer explicitly requires GCP Pub/Sub or FCM.

## Releases

Releases are cut from `main` by pushing a version tag:

```bash
git tag v1.2.3 && git push origin v1.2.3
```

The `Release` workflow (self-hosted runner) then runs the backend tests, exports
the web console, cross-compiles `relay` (postgres build, console embedded) and
`action-gateway`, the edge `relay-agent`, `relayctl` and the agent `relay-mcp` for linux/amd64 and linux/arm64, checks that the binaries report
the tag via `--version`, pushes `ghcr.io/<owner>/relay` and
`ghcr.io/<owner>/action-gateway` images (linux/amd64), and creates a GitHub Release
with the tarballs and `SHA256SUMS`. A tag containing `-` (for example `v1.2.3-rc.1`)
is marked as a prerelease and does not move `:latest`.

To rehearse without publishing, run **Actions → Release → Run workflow** (it builds
everything and keeps the tarballs for three days), or build locally with
`scripts/release-build.sh v1.2.3`.

## Data retention and export

**Retention.** By default Relay keeps every event forever. Set `RELAY_EVENT_RETENTION_DAYS` (minimum 7) to delete old events automatically; a sweep runs at startup and then hourly.

- Only **finished** events are deleted (`verified`, `failed`, `escalated`), together with their timeline, acknowledgements, notifications, actions, verifications and jobs. Anything still in flight is kept however old it is, so an accepted event is never lost mid-loop.
- Age is measured from the event's last update, not from when it was accepted.
- Deleting an event also frees its **idempotency key**. Duplicate suppression therefore holds within the retention window only. Keep the window longer than your clients' longest retry horizon, which is why values below 7 days are raised to 7.
- Each sweep is bounded (up to 100,000 events) and logged (`event retention swept`). Admin audit entries are not touched.

**Export.** `GET /v1/events/export` (any role that can read events, including a viewer API key) streams the tenant's events as NDJSON (default) or CSV (`?format=csv`), newest first. Filters: `from`, `to` (RFC 3339 or `YYYY-MM-DD`; a bare `to` date includes that day), `type`, `severity`, `state`, `limit` (default 10,000, max 100,000). The console's **Export all** button on Events uses it. It is limited to 6 requests per minute per tenant. Export before shortening retention if you need the history.

```bash
curl -H "Authorization: Bearer $RELAY_KEY" \
  "https://relay.example/v1/events/export?format=csv&from=2026-10-01&severity=critical" -o critical.csv
```
