# Zyvor Relay

**On-prem and edge reliability control plane** for durable events, acknowledged notifications, idempotent actions and verified outcomes.

> **Never lose an accepted event. Never knowingly execute a critical side effect twice. Never call an action successful until the expected outcome is verified.**

**Site:** [zyvorai.github.io/relay-site](https://zyvorai.github.io/relay-site/) (public, source in `site/`, publish with `make site-publish`) · **Repository:** [github.com/zyvorai/relay](https://github.com/zyvorai/relay) (private) · **Module:** `github.com/zyvorai/relay/backend` · **Naming:** [docs/NAMING.md](docs/NAMING.md)

Runs **without GCP**: laptop PoV, edge VMs, Docker appliances, and private Kubernetes / k3s (Postgres pod + Action Gateway + Relay). Cloud Pub/Sub/FCM adapters are optional only.

## Clone

```bash
git clone git@github.com:zyvorai/relay.git
cd relay           # the commands below start from the repository root
```

## Deployment (primary)

| Tier | Command |
|------|---------|
| Laptop | `cd backend && RELAY_TENANT=fasal-edge go run ./cmd/relay` |
| Edge VM (memory) | `make deploy-remote H=HOST U=user` |
| Edge + Forge decisions | `RELAY_PORT=18080 RELAY_FORGE_BASE_URL=http://127.0.0.1:30631 RELAY_FORGE_API_KEY=… ./scripts/deploy-remote.sh HOST operator --quick --build-local` |
| Docker | `docker compose up -d --build relay` |
| **k3s full stack** (Postgres + gateway + Relay) | `make deploy-edge-k8s H=HOST U=user` |

Verified reference lab: `https://<ephemeral-ip>:18080` (Postgres, self-signed TLS, **OIDC**, live notify) · Pub/Sub gateway `:18083` · Mailpit UI `:18025` · Keycloak `auth.<ephemeral-ip>.nip.io:30591` · `./scripts/lab-prod-all.sh` (**PASS=10**).

## What is implemented

- **Multi-tenant** — one process serves many tenants: registry (add/modify/purge/delete), fully isolated per-tenant data and live dispatch, superadmin role, category-scoped deploy/purge, admin audit trail — [docs/MULTI_TENANCY.md](docs/MULTI_TENANCY.md)  
- **Security** — custom JWT auth with per-token revocation (immediate logout, not TTL-delayed) and rate limiting (login / event ingestion / tenant creation) — [docs/SECURITY.md](docs/SECURITY.md)  
- Durable events, transactional outbox / inbox, leased jobs + DLQ (list / replay / resolve)  
- **Multi-queue async workers** — notify / escalate / act / outbox pools (`RELAY_NOTIFY_WORKERS`, …); per-channel notify jobs; critical severity prioritized over bulk advisories — [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md#async--multi-queue-notification-volume)  
- Correlation IDs (auto-gen on accept) + structured slog + Prometheus `/metrics` (`relay_jobs_pending`)  
- Exponential backoff (`BackoffDuration` 2s→60s) on jobs and outbox publish retries  
- Circuit breakers around notify channels and action execution  
- State machine: Accept → Notify → Ack → Act → Verify (`escalated` / `failed` / `awaiting_decision`)  
- **Optional Forge Decision Records** — policy `decision_backend: forge`; AI recommends, human freezes/attests; native path remains default  
- Terminal states protected from worker race (reject stays `failed`)  
- Notify: mocks when `RELAY_DEMO=true`; live SMTP/SMS/WhatsApp/Slack/Teams/FCM when demo=false (lab: Mailpit + catcher)  
- Bus: in-process mock by default  
- Helm chart (edge defaults): `deploy/helm/zyvor-relay/` (kustomize / `deploy-edge-k8s` remains primary)  
- **`cmd/action-gateway`** — persist Idempotency-Key before side effects  
- Postgres or memory store; OIDC (required for lab/customer prod) + optional demo login  
- k8s: Postgres PVC, Action Gateway, Relay, ReliabilityPolicy CRD  
- Fasal scenario catalog + `scripts/fasal-scenarios.sh` (L10)  
- Fasal Pub/Sub gateway catalog (all 10 event types) + `scripts/fasal-pubsub-catalog-smoke.sh` (L12)  
- Decision backend scenarios + `scripts/decision-backend-scenarios.sh` (L11)  
- Notify flood regression + `scripts/notify-flood.sh`  
- **Embedded operator console** — Expo web build compiled into the Go binary (`backend/internal/webui/`, `go:embed dist/`), served at `/`. Admin **Settings** edits full tenant config ([docs/UX_SETTINGS.md](docs/UX_SETTINGS.md)). Visual system: matches Fabric / zyvor.dev (orange Z lockup, AirPods palette) — [docs/UX.md](docs/UX.md). Build with `scripts/build-webui.sh` before deploy (`deploy-remote.sh` runs this automatically)  
- Operator UX — [docs/UX.md](docs/UX.md)  
- Verification suite — [docs/VERIFICATION_SUITE.md](docs/VERIFICATION_SUITE.md)  

## Quick start

```bash
cd backend && RELAY_TENANT=fasal-edge go run ./cmd/relay
# http://localhost:8080  ·  demo / demo
# RELAY_TENANT is required: with it unset the tenant registry is empty and
# every login (including demo / demo) fails with "invalid credentials".
# Setting it bootstraps that single tenant; any tenant ID will do.


# Optional, each in a second terminal from the repository root:
cd frontend && npm install && npm start     # console dev server
make verify
```

### Edge VM (single binary)

TLS is native in the binary (self-signed cert, generated and reused automatically —
no reverse proxy). Remote deploy is **HTTPS-only**; plain HTTP is not supported.

```bash
make deploy-remote H=192.168.1.50 U=operator
curl -k https://192.168.1.50:8443/healthz
# open https://192.168.1.50:8443/ in a browser for the operator console (embedded in the binary)
```

### k3s full stack (Postgres pod wired)

```bash
make deploy-edge-k8s H=<ephemeral-ip> U=operator
curl http://<ephemeral-ip>:30808/readyz
# smoke + reliability + UX API run automatically
```

### Docker (on-prem)

```bash
docker compose up -d --build relay
docker compose --profile postgres up -d --build postgres relay-postgres   # :8081
docker compose --profile gateway up -d --build action-gateway            # :8090
```

## Verify

```bash
make verify                              # L0–L7 local
make verify-remote H=HOST U=user         # + L8 SSH memory deploy
make deploy-edge-k8s H=HOST U=user       # L9 k3s Postgres stack + E2E
BASE=http://HOST:30808 ./scripts/smoke.sh
BASE=http://HOST:30808 ./scripts/reliability-matrix.sh
BASE=http://HOST:30808 ./scripts/ux-api-matrix.sh
BASE=http://HOST:30808 ./scripts/fasal-scenarios.sh   # L10 Fasal / farm scenarios
RELAY_TLS_INSECURE=1 BASE=https://HOST:18080 ./scripts/chrome-ui-test.sh   # L13 Chrome UI
make e2e-ui                              # console browser tests (Playwright, local relay)
make runner-health                       # read-only check of the self-hosted CI runner
```

## Layout

```text
backend/cmd/relay, action-gateway
backend/internal/webui/   go:embed dist/ — built frontend, served at / (see build-webui.sh)
frontend/                 Expo console; theme in src/theme.js
e2e/                      Playwright browser tests for the console (make e2e-ui)
config/ports.yaml         Single source of truth for default ports
k8s/                      namespace zyvor-relay, postgres, gateway, relay, overlays/edge
scripts/                  smoke, matrix, ux-api, fasal-scenarios, verify-all,
                          chrome-ui-test (L13 headless Chrome console),
                          build-webui (compiles frontend into backend/internal/webui/dist),
                          deploy-remote, deploy-k8s, deploy-edge-k8s
                          lib/ports.sh — loads config/ports.yaml (env vars still win)
docs/                     naming, plan, deploy, architecture, UX, verification, Fasal
infra/gcp/                optional cloud only
docker-compose.yml        memory / postgres / gateway profiles (ports from config/ports.yaml)
```

## Reliability

Zyvor Relay does not claim universal exactly-once across humans and radios. It provides durable acceptance, duplicate suppression, leased jobs, provider recording, ACK, durable intents, downstream idempotency, verification, and audit. See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Documentation map

| Doc | Contents |
|-----|----------|
| [config/ports.yaml](config/ports.yaml) | Single source of truth for every default port (deploy scripts, docker-compose) |
| [docs/NAMING.md](docs/NAMING.md) | Product vs repo vs k8s names |
| [docs/COMPARISON.md](docs/COMPARISON.md) | Vs OnCall / Temporal / IoT — what Relay owns |
| [docs/brand/](docs/brand/) | Zyvor logos (PNG / WebP / favicon SVG) |
| [docs/CUSTOMER_RELEASE.md](docs/CUSTOMER_RELEASE.md) | PoV Ready · Lab Production Posture · Customer Production Ready |
| [docs/CUSTOMER_DEPLOY.md](docs/CUSTOMER_DEPLOY.md) | Customer deploy P0/P1 checklist + pilot sequence |
| [docs/CUSTOMER_HANDOFF.md](docs/CUSTOMER_HANDOFF.md) | Remote-only customer handoff (no site visit for config) |
| [docs/GAPS.md](docs/GAPS.md) | Remaining customer-owned secrets only |
| [docs/UX_SETTINGS.md](docs/UX_SETTINGS.md) | All configs editable via admin Settings |
| [docs/MULTI_TENANCY.md](docs/MULTI_TENANCY.md) | Tenant registry, per-tenant dispatch isolation, superadmin, category-scoped deploy/purge |
| [docs/SECURITY.md](docs/SECURITY.md) | Auth model, token revocation, rate limiting |
| [docs/ATLAS_STORAGE.md](docs/ATLAS_STORAGE.md) | Atlas storage control plane — Postgres PVC + backups |
| [config/customer.env.example](config/customer.env.example) | Production env template (OIDC, TLS, probe, live act) |
| [config/lab-fasal-demo.env.example](config/lab-fasal-demo.env.example) | Zyvor `212` lab env (OIDC + Mailpit notify) |
| [scripts/lab-prod-all.sh](scripts/lab-prod-all.sh) | Full lab verification (OIDC auth → Chrome → prod gate) |
| [scripts/lab-notify-deploy.sh](scripts/lab-notify-deploy.sh) | Lab Mailpit + SMS/FCM catcher |
| [docs/FASAL_PILOT_WEEKS.md](docs/FASAL_PILOT_WEEKS.md) | Fasal Week 1–3 pilot exit criteria |
| [docs/RELIABILITY_EVIDENCE_TEMPLATE.md](docs/RELIABILITY_EVIDENCE_TEMPLATE.md) | Blank E1–E7 evidence sheet for a customer site |
| [docs/runbooks/DLQ.md](docs/runbooks/DLQ.md) | Operator DLQ inspect / replay / resolve |
| [docs/OPERATIONAL_SLO.md](docs/OPERATIONAL_SLO.md) | Ops SLIs / targets (**not** contractual) |
| [docs/ACTION_GATEWAY_CONTRACT.md](docs/ACTION_GATEWAY_CONTRACT.md) | Action Gateway / FasalJet adapter HTTP contract |
| [docs/FASALJET_WEEK2.md](docs/FASALJET_WEEK2.md) | Live FasalJet adapter credentials runbook |
| [examples/fasaljet-adapter](examples/fasaljet-adapter) | Stub + `FASALJET_MODE=live` adapter |
| [k8s/ha/](k8s/ha/) | Optional CloudNativePG / Patroni-class HA example |
| [docs/ALERT_RECEIVERS.md](docs/ALERT_RECEIVERS.md) | Native Alertmanager and Grafana webhook receivers (`/v1/ingest/*`) |
| [docs/WEBHOOKS.md](docs/WEBHOOKS.md) | Signed outbound webhooks (Standard Webhooks), topics, retries |
| [docs/REPLAY.md](docs/REPLAY.md) | Replay an event: resend the page, or restart a finished incident |
| [docs/SDKS.md](docs/SDKS.md) | Go, TypeScript and Python clients with safe retries |
| [docs/AGENTS.md](docs/AGENTS.md) | AI agents via MCP: propose, never approve (agent role, `relay-mcp`) |
| [docs/ONCALL.md](docs/ONCALL.md) | People, teams, schedules, cover and routing escalations to whoever is on call |
| [docs/NOISE_CONTROL.md](docs/NOISE_CONTROL.md) | Silences, maintenance windows, grouping repeats, inhibition |
| [docs/REPLY_TO_ACK.md](docs/REPLY_TO_ACK.md) | Acknowledge from a notification link or an SMS reply (acknowledge only) |
| [docs/INSIGHTS_AND_TRACING.md](docs/INSIGHTS_AND_TRACING.md) | `/v1/insights` (MTTA, MTTR, rates) and W3C trace propagation |
| [examples/alertmanager-webhook](examples/alertmanager-webhook) | Alertmanager/OnCall → Relay Accept |
| [docs/FASAL_ACCOMMODATION.md](docs/FASAL_ACCOMMODATION.md) | How to accommodate fasal.co |
| [docs/FASAL_PUBSUB_GATEWAY.md](docs/FASAL_PUBSUB_GATEWAY.md) | On-prem Pub/Sub-compatible gateway for Fasal (no public cloud) |
| [github.com/zyvorai/relay-pubsub](https://github.com/zyvorai/relay-pubsub) | **OSS** Google Pub/Sub gateway → Relay (`relay-events` backend) |
| [github.com/zyvorai/relay-edge](https://github.com/zyvorai/relay-edge) | **OSS** farm-domain companion — seasons, sites/zones, devices, contacts, probes |
| [examples/fasal-pubsub-gateway](examples/fasal-pubsub-gateway) | Go reference gateway (same wire contract as relay-pubsub) |
| [docs/presentations/fasal/](docs/presentations/fasal/) | Colorful Fasal PDFs (edge stack + control loop) — `make fasal-pdfs` |
| [docs/ON_PREM_EDGE_PLAN.md](docs/ON_PREM_EDGE_PLAN.md) | Deployment strategy (primary) |
| [docs/EDGE_OFFLINE.md](docs/EDGE_OFFLINE.md) | Edge spool (`relay-agent`): accept events offline, deliver exactly once |
| [docs/AWS_IOT_EVENTS_MIGRATION.md](docs/AWS_IOT_EVENTS_MIGRATION.md) | Migrating AWS IoT Events models with `relayctl` |
| [docs/APPROVALS.md](docs/APPROVALS.md) | Approval tiers: single, dual (four eyes) and auto (low risk only) |
| [docs/VERIFICATION.md](docs/VERIFICATION.md) | Multi-signal verification, stability window and verification deadline |
| [docs/ROLLBACK.md](docs/ROLLBACK.md) | Automatic rollback when a verified outcome fails |
| [docs/PAYLOAD_SCHEMAS.md](docs/PAYLOAD_SCHEMAS.md) | Optional per-policy validation of event payloads |
| [docs/CI.md](docs/CI.md) | CI workflows, self-hosted runner, browser e2e, cleanup and health check |
| [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | Step-by-step local → edge VM → Compose → k3s |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Control loop, topology, **async multi-queue notify** |
| [docs/presentations/relay/Zyvor-Relay-Architecture.pdf](docs/presentations/relay/Zyvor-Relay-Architecture.pdf) | Full product & architecture PDF (laws, loop, topology, deploy) |
| [docs/presentations/fasal/DEMO_RUNBOOK.md](docs/presentations/fasal/DEMO_RUNBOOK.md) | Fasal live demo → zyvor.dev (Pub/Sub + SQL) |
| [docs/presentations/fasal/Zyvor-Relay-Fasal-E2E-Demo.odt](docs/presentations/fasal/Zyvor-Relay-Fasal-E2E-Demo.odt) | OpenDocument brief of the Fasal E2E demo lab |
| [docs/presentations/fasal/Zyvor-Relay-Fasal-Demo-Explained.pdf](docs/presentations/fasal/Zyvor-Relay-Fasal-Demo-Explained.pdf) | Non-tech PDF: what Relay does, simulation diagrams, talk track |
| [docs/presentations/fasal/Zyvor-Relay-Fasal-Demo-Technical.pdf](docs/presentations/fasal/Zyvor-Relay-Fasal-Demo-Technical.pdf) | Technical PDF: topology, wire contract, state machine, SQL, redeploy |
| [agentops/](agentops/) | Adjacent AgentOps POC (event→incident→agent→approval); separate binary |
| [docs/UX.md](docs/UX.md) | Operator console — Fabric / zyvor.dev chrome, screens, buttons |
| [docs/VERIFICATION_SUITE.md](docs/VERIFICATION_SUITE.md) | L0–L13 test layers |
| [docs/RELIABILITY_EVIDENCE.md](docs/RELIABILITY_EVIDENCE.md) | Chaos / failure-matrix evidence template |
| [docs/RELIABILITY_TEST_PLAN.md](docs/RELIABILITY_TEST_PLAN.md) | Production hardening gates |
| [docs/PRODUCT_CHECKLIST.md](docs/PRODUCT_CHECKLIST.md) | Feature status |
| [TEST_RESULTS.md](TEST_RESULTS.md) | Latest validation results |
| [infra/gcp/README.md](infra/gcp/README.md) | Optional cloud only |

## License

Commercial subscriptions and support: see [docs/SUBSCRIPTION-MODEL.md](docs/SUBSCRIPTION-MODEL.md).

[Apache-2.0](LICENSE) · Copyright 2026 Zyvor AI Labs
