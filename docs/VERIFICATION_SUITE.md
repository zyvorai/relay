# Verification suite plan

How we prove **Zyvor Relay** works end-to-end — unit → API/UX → reliability matrix → Fasal scenarios → edge deploy → **k3s Postgres stack**.

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

## Layers

| Layer | Command | What it proves |
|-------|---------|----------------|
| **L0 Lint/build** | `go vet`, `go build` relay + action-gateway | Compiles cleanly |
| **L1 Unit** | `go test ./...` | Control-loop, auth, gateway, action idempotency, reject/terminal races |
| **L2 Postgres** | `go test -tags postgres ./...` | Durable store, outbox, duplicate counter |
| **L3 Frontend** | `cd frontend && npm test` | UX helpers (tones, tagColor, filters, integrity); theme tokens in `src/theme.js` — [UX.md](UX.md) |
| **L4 Manifests** | k8s YAML parse / `deploy-k8s.sh validate` | Manifests valid |
| **L5 Smoke** | `scripts/smoke.sh` | Happy path → verified + duplicate suppress |
| **L6 Reliability** | `scripts/reliability-matrix.sh` | Idempotency×100, notify fail, verify fail, disease-critical |
| **L6b Notify flood** | `scripts/notify-flood.sh` | Accept stays fast under bulk advisories; notify backlog drains |
| **L7 UX API** | `scripts/ux-api-matrix.sh` | Dashboard, events, policies, providers, reject→failed, OIDC shape |
| **L8 Remote VM** | `deploy-remote.sh --quick --build-local` | L5–L7 on SSH memory deploy |
| **L9 k3s stack** | `make deploy-edge-k8s H=… U=…` | Postgres pod + gateway + Relay NodePort E2E |
| **L10 Fasal scenarios** | `scripts/fasal-scenarios.sh` | Irrigation/disease/fertigation/soil/pump + advisories + escalate + fail paths |
| **L11 Decision backends** | `scripts/decision-backend-scenarios.sh` | Native approve→act; optional Forge Decision Record → human freeze → act / reject |
| **L12 Fasal Pub/Sub gateway** | `scripts/fasal-pubsub-catalog-smoke.sh` | All 10 catalog event types through a Pub/Sub gateway ([examples/fasal-pubsub-gateway](../examples/fasal-pubsub-gateway) or OSS [relay-pubsub](https://github.com/zyvorai/relay-pubsub)): 5 critical → `pol_critical_farm` → action executed; 5 advisory → notify-only |
| **L13 Chrome UI** | `scripts/chrome-ui-test.sh` | Headless Chrome: login, all routes, Settings save, Run scenario → Ack / Approve & execute / Reject+CONFIRM, deep-link `/events/:id`, manual intake, filters, all scenario cards, mobile viewport, zero page errors |
| **L14 Multi-tenancy API** | `scripts/multi-tenancy-test.sh` | curl-only: superadmin tenant CRUD, per-tenant data + dispatch isolation, category-scoped purge, admin audit trail, token revocation, rate limiting — [MULTI_TENANCY.md](MULTI_TENANCY.md) · [SECURITY.md](SECURITY.md) |
| **L15 Chrome Tenants** | `scripts/chrome-tenants-test.sh` | Headless Chrome, superadmin session: nav collapses to Tenants-only, list renders, Edit round-trips without clobbering `template_id`, Purge confirm-dialog flow |
| **Lab prod all** | `scripts/lab-prod-all.sh` | Remote 212 lab: OIDC auth, smoke→chaos→catalog→Chrome→export Settings prod gate→pg_dump |
| **Lab notify** | `scripts/lab-notify-deploy.sh` | Mailpit SMTP + SMS/FCM catcher for live escalation fcm→sms→email |

**Existing Postgres upgraded to current code:** `deploy-edge-k8s.sh`'s `postgres-init` ConfigMap and older lab/customer Postgres instances only ever bootstrap migrations 001–006. A relay binary built after the multi-tenancy/category/admin-audit/token-revocation work needs 007–010 (`relay_categories`, `relay_tenants`, `relay_admin_audit`, `relay_revoked_tokens`) too, or it exits on `catalog.SeedIfEmpty`/Settings-load errors at boot (`relation "relay_tenants" does not exist`). Apply the missing files by hand once per existing DB (`psql -U relay -d relay < backend/migrations/00N_*.sql`, idempotent) before redeploying current code onto it — confirmed via L9 (k3s) and the lab prod-posture Postgres, both of which had only 001–006 applied and needed this.

Orchestrator: `scripts/verify-all.sh` (L0–L8).  
Lab production posture: `scripts/lab-prod-all.sh` (requires Keycloak on lab + `scripts/lib/auth.sh`; notify via `lab-notify-deploy.sh`).  
Latest lab sign-off: [TEST_RESULTS.md](../TEST_RESULTS.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md).  
Browser console: L13, L15 (require Google Chrome/Chromium + Node).  
Multi-tenancy (L14, L15): run manually against a target booted with `RELAY_SUPERADMIN_USER`/`PASSWORD` set — **not** chained into `verify-all.sh`/`lab-prod-all.sh` (L14 deliberately exhausts the login rate limit as its own check, which would 429 a script run immediately after it from the same source).  
k3s durable path: `make deploy-edge-k8s`.  
Fasal customer accommodation: [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md).  
Decision backends (native vs Forge): [ARCHITECTURE.md](ARCHITECTURE.md#approval-backends-native-vs-forge).  
Async notify / multi-queue: [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume).

```bash
# Full Zyvor lab (OIDC + live notify)
./scripts/lab-notify-deploy.sh
./scripts/lab-prod-all.sh

# Notify volume (accept latency + drain)
COUNT=200 BASE=http://127.0.0.1:8080 ./scripts/notify-flood.sh

# L11 on lab 212 (Forge co-located)
BASE=https://<ephemeral-ip>:18080 \
FORGE_BASE=http://<ephemeral-ip>:30631 \
RELAY_TLS_INSECURE=1 \
FORGE_API_KEY=<from forge-api-gateway-secret> \
  ./scripts/decision-backend-scenarios.sh

# L14 + L15 — multi-tenancy (target must be booted with superadmin set)
RELAY_SUPERADMIN_USER=root RELAY_SUPERADMIN_PASSWORD=<...> \
RELAY_TLS_INSECURE=1 BASE=https://<ephemeral-ip>:8443 \
  ./scripts/multi-tenancy-test.sh
RELAY_SUPERADMIN_USER=root RELAY_SUPERADMIN_PASSWORD=<...> \
RELAY_TLS_INSECURE=1 BASE=https://<ephemeral-ip>:8443 \
  ./scripts/chrome-tenants-test.sh
```

After chaos / multi-zone / provider-outage runs, fill [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md).

## Product lines covered

1. **Never lose an accepted event** — L1/L2 CreateEvent + outbox; L5/L6/L9 accept path  
2. **Never double-execute critical actions** — L1 gateway/action; L6/L9 idempotency + gateway wire  
3. **Never verified without evidence** — L1/L6/L9 verification-failure scenario  

## UX surfaces → API checks (L7)

Visual design (Apple Store light theme, Action Blue CTAs, button kinds) is specified in [UX.md](UX.md) and validated via L13 `scripts/chrome-ui-test.sh` after deploy; L7 covers API contracts only.

| Console surface | API assertions |
|-----------------|----------------|
| Shell health | `/healthz` ok, `/readyz` ready |
| Login | `/v1/auth/login`; `/v1/auth/oidc/config` has `enabled` |
| Overview | dashboard counters + providers |
| Events | `/v1/events` items[] |
| Event detail | event + timeline + notifications + actions + verifications |
| Policies / Providers | list endpoints |
| Reject | `decision=reject` → `failed` (polled; terminal protected) |
| Simulator intake | `POST /v1/events` + duplicate |
| Settings | `GET/PUT /v1/settings`, Save & apply, export env (`GET /v1/settings/env`) |

## L13 Chrome UI (operator console)

Runs against the **embedded** web console (same origin as API). Uses real button labels:

- Simulator: **Run scenario** (not `Run`)
- Event detail: **Acknowledge**, **Approve & execute**, **Reject** → confirm dialog **CONFIRM**
- Events filters: **Awaiting Ack** (not `Awaiting`)
- Deep link: load `/events/:id` with session in `localStorage` — do not full-page navigate away before session restores

```bash
# Lab HTTPS (self-signed)
RELAY_TLS_INSECURE=1 BASE=https://<ephemeral-ip>:18080 ./scripts/chrome-ui-test.sh
# Artifacts: .chrome-ui-out/results.json
```

## Reference environments

| Profile | URL | Store |
|---------|-----|--------|
| Local | `http://127.0.0.1:8080` | memory |
| Edge VM | `http://HOST:8443` | memory (default) |
| **k3s full stack** | `http://HOST:30808` | **Postgres** + Action Gateway |

Demo auth: `demo` / `demo` when `RELAY_DEMO=true`.

Example verified host: `operator@<ephemeral-ip>:30808` — see [TEST_RESULTS.md](../TEST_RESULTS.md).

## Not in this suite

Site HA Postgres failover, air-gap cert rotation, multi-site WAN partition, contractual 99.99% SLO — [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md).

GCP/GKE chaos is out of primary scope (optional cloud only).
