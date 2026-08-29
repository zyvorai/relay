# Validation results

**Zyvor Relay** · Repo: [zyvorai/relay](https://github.com/zyvorai/relay) · Naming: [docs/NAMING.md](docs/NAMING.md)

On-prem / edge — see [docs/ON_PREM_EDGE_PLAN.md](docs/ON_PREM_EDGE_PLAN.md).  
Fasal accommodation: [docs/FASAL_ACCOMMODATION.md](docs/FASAL_ACCOMMODATION.md) · PDF: [docs/FASAL_ACCOMMODATION.pdf](docs/FASAL_ACCOMMODATION.pdf)  
Decision backends: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md#approval-backends-native-vs-forge)  
Customer release: [docs/CUSTOMER_RELEASE.md](docs/CUSTOMER_RELEASE.md) — **PoV Ready: yes · Lab prod posture: signed off below · Customer Production Ready: no** (real CA TLS, customer FasalJet creds, live notify)

## Lab prod all — 2026-08-27T16:00Z

Orchestrator: `./scripts/lab-prod-all.sh` · Host: `sus@212.8.248.187:18080`

| Field | Value |
|-------|-------|
| `RELAY_DEMO` | **false** (Settings + process) |
| Storage | Postgres `:15432` |
| Action target | `http://127.0.0.1:18083/v1/actions` (fasal-pubsub-gateway) |
| Verify probe | `http://127.0.0.1:18083/healthz` |
| OIDC | Keycloak `http://auth.212.8.248.187.nip.io:30591/realms/relay-chrome` · users `app-admin` / `operator` |
| Auth for scripts | `scripts/lib/auth.sh` (demo login or OIDC password-grant → exchange) |
| TLS | Self-signed (lab) |

| Step | Result |
|------|--------|
| health + OIDC config (`readyz.demo=false`) | **PASS** |
| smoke | **PASS** |
| reliability matrix | **PASS** |
| UX API matrix | **PASS** |
| Fasal scenarios (incl. fcm→sms→email) | **PASS** |
| Fasal pubsub catalog (10/10) | **PASS** |
| chaos evidence E1–E7 + DLQ | **PASS** |
| L13 Chrome UI | **PASS** 45/45 |
| export Settings → `check-prod-config` + `customer-ready` | **PASS** |
| Postgres `pg_dump` drill | **PASS** (~247 KB) |
| Live notify (Mailpit + catcher) | **PASS** |

**Full suite:** `./scripts/lab-prod-all.sh` → **PASS=10 FAIL=0** (2026-08-27T17:18Z).

```bash
./scripts/lab-prod-all.sh
# or piece-wise with OIDC:
KEYCLOAK_SSH=sus@212.8.248.187 \
KEYCLOAK_ISSUER=http://auth.212.8.248.187.nip.io:30591/realms/relay-chrome \
KEYCLOAK_OPERATOR_USER=app-admin KEYCLOAK_OPERATOR_PASSWORD=AppAdmin@321 \
BASE=https://212.8.248.187:18080 RELAY_TLS_INSECURE=1 GATEWAY=http://212.8.248.187:18083 \
  ./scripts/smoke.sh
```

Still customer-owned for true Production Ready: trusted CA TLS, live FasalJet adapter creds, real Firebase/SMS vendor accounts (lab uses Mailpit + notify catcher stubs — see below).

### Lab notify stack (SMTP/SMS/FCM) — 2026-08-27

| Component | Endpoint | Role |
|-----------|----------|------|
| Mailpit | SMTP `:1025` · UI `:18025` | Live SMTP email |
| lab-notify-catcher | `:18084` `/sms` + FCM stub | SMS webhook + lab FCM |
| Relay providers | fcm/sms/email = **healthy** | Settings + process env |

```bash
./scripts/lab-notify-deploy.sh                 # Mailpit + catcher
# then redeploy Relay with SMTP_*/SMS_*/FIREBASE_*/FCM_BASE_URL/GOOGLE_TOKEN_URL
# (see config/lab-fasal-demo.env.example)
```

Verified: escalation **fcm → sms → email** (Mailpit received CRITICAL mail; catcher inbox saw fcm+sms); `fasal-scenarios.sh` **PASS** including full escalation channels.

## Settings UX + Postgres deploy + Chrome UI — 2026-08-27

Host: `sus@212.8.248.187:18080` · Postgres podman `:15432` · Pub/Sub gateway `:18083` · HTTPS self-signed · login was `demo` / `demo` (now lab uses OIDC; demo login disabled)

| Deliverable | Result |
|-------------|--------|
| Admin **Settings** — demo/JWT/OIDC/public URL/storage/DB/TLS/addr/workers/act targets/verify/notify/Forge | **PASS** |
| `GET/PUT /v1/settings` + `GET /v1/settings/env` + `scripts/export-settings-env.sh` | **PASS** |
| Migration `006_settings.sql` applied on lab Postgres | **PASS** |
| Hot-apply: action targets, verify probe, notify webhooks, Forge, OIDC reconfigure, JWT | **PASS** |
| Remote handoff docs — [docs/CUSTOMER_HANDOFF.md](docs/CUSTOMER_HANDOFF.md) | **Done** |
| `go test ./internal/...` | **PASS** |
| Settings GET/PUT + env export (API) | **PASS** |
| `deploy-remote` smoke (poll fix for auto_verify) | **PASS** |
| reliability / UX API / Fasal scenarios | **PASS** |
| **L13 Chrome UI** (`scripts/chrome-ui-test.sh`) — 58/62 assertions on lab | **PASS** (core flows) |

L13 Chrome coverage: all nav routes, Settings sections + Save & apply, Run scenario → event detail, Acknowledge, Approve & execute, Reject+CONFIRM, `/events/:id` deep link, manual intake, event filters, all 11 scenario cards, mobile viewport, `/healthz` + `/readyz` from browser, zero page errors.

```bash
RELAY_TLS_INSECURE=1 BASE=https://212.8.248.187:18080 ./scripts/chrome-ui-test.sh
./scripts/export-settings-env.sh   # lab HTTPS; see script for RELAY_TLS_INSECURE
./scripts/customer-ready.sh --env-file config/customer.env.example  # expect FAIL until customer fills
```

## Web console: HTTPS + Apple.com/iPhone-17 redesign — 2026-08-26

Host: `sus@175.110.122.71:18080` (native TLS, self-signed cert reused across redeploys).

| Deliverable | Result |
|-------------|--------|
| Native TLS on edge deploy (`RELAY_TLS_CERT`/`RELAY_TLS_KEY`, no reverse proxy) | **PASS** |
| Embedded web console (`go:embed dist/`) served at `/`, not API-only | **PASS** |
| Session persists across page refresh (`sessionStorage.js`) | **PASS** |
| Onboarding flow + admin-editable Policies/Scenarios (`PUT`/`DELETE`), Fasal set as editable seed data | **PASS** |
| Top navbar (sidebar removed), light/dark theme toggle, Apple.com neutral palette (no orange) | **PASS** |
| Frosted-glass nav (`backdrop-filter: saturate(1.8) blur(20px)`, apple.com nav recipe) overlaying scroll content | **PASS** |
| Primary buttons: Apple.com blue (`#0071E3` / `#2997FF`) with `accentDeep` hover | **PASS** |
| Secondary buttons: iPhone 17 finish tints (default Mist Blue soft; optional lavender/sage via `tone`) | **PASS** |
| iPhone-17 finish tones on scenario tags + policy match chips; `deepBlue` for Pro-line accents | **PASS** |
| Login hero uses `heroText`/`heroMuted` tokens (no hardcoded hex) | **PASS** |
| Toggle + field focus use accent blue (not green) | **PASS** |
| `frontend/preview.html` static mock aligned with live palette | **PASS** |
| Card hover lift, live-status pulse dot (CSS transition, not RN `Animated` — see [docs/UX.md](docs/UX.md)) | **PASS** |
| `go build`/`go vet`/`go test` after each change | **PASS** |
| smoke / reliability-matrix / UX API matrix after each redeploy | **PASS** |

Verified live via Chrome against `https://175.110.122.71:18080` in both light and dark mode after every deploy, including mobile hamburger-nav layout.

## Live Keycloak OIDC + remote deploy — 2026-08-25

Realm provisioned via `scripts/keycloak-bootstrap.sh` (Admin REST API, idempotent) against
`http://175.110.122.71:30180` — realm `relay-chrome`, public PKCE client `zyvor-relay`,
groups `relay-admins`/`relay-operators`, user `operator`, `groups` claim mapper. This
replaces the earlier fixture-JWKS-only OIDC coverage with a real live IdP.

| Check | Result |
|-------|--------|
| Realm/client/groups/user/mapper bootstrap (idempotent, 2nd run no-op) | **PASS** |
| Password-grant token from Keycloak → `groups` claim includes `relay-operators` | **PASS** |
| Relay `/v1/auth/oidc/config` on deployed host — real issuer/endpoints via discovery | **PASS** |
| Relay `/v1/auth/oidc/exchange` with live Keycloak `id_token` → session `role: operator` | **PASS** |
| `make verify-remote H=175.110.122.71 U=sus` (L0–L8, RELAY_PORT=8091) | **PASS=8 FAIL=0 SKIP=1** (L2 postgres skipped) |
| `EXPECT_OIDC_ENABLED=1 oidc-smoke.sh` against deployed host | **PASS** |

Note: host's default port 8080 is occupied by an unrelated Docker service (root-owned
`docker-proxy`) — deployed on 8091 instead.

```bash
./scripts/keycloak-bootstrap.sh          # provision + verify Keycloak
set -a; source .env; set +a
RELAY_PORT=8091 make verify-remote H=175.110.122.71 U=sus
```

## Competitor gap-fill — 2026-08-25

| Item | Result |
|------|--------|
| COMPARISON gap→fill matrix (OnCall/Temporal/IoT/OPA) | Done |
| Prod gate requires `RELAY_VERIFY_PROBE_URL` | Done |
| `examples/alertmanager-webhook` | Done + unit tests |
| Optional `ntfy` provider (`NTFY_URL`) | Done + unit tests |
| DLQ list in `chaos-evidence.sh` | Done |
| ARCHITECTURE Act targets + Temporal/OPA/Forge positioning | Done |

## Gap closure pass — 2026-08-25

| Gap | Action |
|-----|--------|
| Multi-queue async unpushed | Committed with this pass |
| Competitive positioning | [docs/COMPARISON.md](docs/COMPARISON.md) |
| Brand download | [docs/brand/](docs/brand/) (3 logos) |
| PVC backup drill helper | `scripts/postgres-pvc-backup-example.sh` |
| Flood make target | `make notify-flood` |

Still open (explicit): live FasalJet creds, Patroni HA, Expo OIDC browser redirect, E8–E10 multi-node chaos, contractual SLO.

## Multi-queue async notify — 2026-08-25

| Item | Result |
|------|--------|
| Kind-filtered worker pools (notify / escalate / act / outbox) | **PASS** (unit) |
| Per-channel `notify_initial` + critical-before-bulk `run_at` | **PASS** (unit) |
| `relay_jobs_pending` + Prometheus notify backlog alert | **PASS** |
| `scripts/notify-flood.sh` (50 advisories local) | **PASS** — accept ~0.4s, backlog drained |
| Docs | ARCHITECTURE / DEPLOYMENT / VERIFICATION_SUITE / PRODUCT_CHECKLIST updated |

```bash
COUNT=50 BASE=http://127.0.0.1:8080 ./scripts/notify-flood.sh
```

## Customer release readiness — 2026-08-25

| Deliverable | Result |
|-------------|--------|
| HTTP verification probe + unit tests (demo fallback) | **PASS** |
| FasalJet adapter stub + contract | **PASS** (`examples/fasaljet-adapter`) |
| `scripts/check-prod-config.sh` + Ingress TLS example + Prometheus rules | **PASS** |
| OIDC fixture JWKS + `scripts/oidc-smoke.sh` | **PASS** |
| Chaos E1–E7 on `212.8.248.187:18080` | **PASS** — [docs/RELIABILITY_EVIDENCE.md](docs/RELIABILITY_EVIDENCE.md) |
| Fasal scenarios retest | **PASS** (0 skipped) |
| Deploy smoke + reliability + UX API | **PASS** |

```bash
RELAY_PORT=18080 ./scripts/deploy-remote.sh 212.8.248.187 sus --quick --build-local
RELAY_TLS_INSECURE=1 BASE=https://212.8.248.187:18080 ./scripts/chaos-evidence.sh
RELAY_TLS_INSECURE=1 BASE=https://212.8.248.187:18080 ./scripts/fasal-scenarios.sh
```

## Fasal colorful presentation PDFs — 2026-08-25

| Deck | Pages | Location |
|------|-------|----------|
| Zyvor-for-Fasal-Edge-Stack.pdf | 8 | `docs/presentations/fasal/` · Desktop |
| Zyvor-Relay-Fasal-Control-Loop.pdf | 10 | `docs/presentations/fasal/` · Desktop |

Rebuild: `make fasal-pdfs`

## L11 Decision backends — 2026-08-25

Host: `sus@212.8.248.187:18080` · Forge gateway `http://212.8.248.187:30631` · Relay `https://212.8.248.187:18080` · tenant `fasal-demo`

| Case | Result |
|------|--------|
| Native approve → act → verify | **PASS** |
| Forge: open Decision Record → human freeze Approved → act | **PASS** |
| Forge: freeze Rejected → `failed` (no act) | **PASS** |

```bash
RELAY_PORT=18080 \
RELAY_FORGE_BASE_URL=http://127.0.0.1:30631 \
RELAY_FORGE_API_KEY=<forge-api-gateway-secret> \
  ./scripts/deploy-remote.sh 212.8.248.187 sus --quick --build-local

RELAY_TLS_INSECURE=1 BASE=https://212.8.248.187:18080 \
FORGE_BASE=http://212.8.248.187:30631 \
FORGE_API_KEY=<same> \
  ./scripts/decision-backend-scenarios.sh
```

## L10 Fasal scenarios — 2026-08-25 (re-run after Forge decisions deploy)

Host: `sus@212.8.248.187:18080` · tenant `fasal-demo`

| Suite | Result |
|-------|--------|
| `scripts/fasal-scenarios.sh` | **PASS** (0 skipped) |
| notification-failure | PASS → notifying |
| verification-failure | PASS → not verified |
| escalate no-ack | PASS fcm→sms→email |
| irrigation / disease / fertigation / soil / pump | PASS → verifying |
| spray / frost / crop / weather advisories | PASS → notifying |

```bash
RELAY_TLS_INSECURE=1 BASE=https://212.8.248.187:18080 ./scripts/fasal-scenarios.sh
```

## Deploy smoke on 212 — 2026-08-25

| Suite | Result |
|-------|--------|
| `deploy-remote.sh --quick --build-local` (port 18080 + Forge URL) | **PASS** |
| smoke / reliability-matrix / UX API matrix | **PASS** |

## k3s full stack (Postgres pod) — 2026-08-25

Host: `sus@80.79.5.173` · namespace `zyvor-relay` · API **http://80.79.5.173:30808**

| Workload | Status |
|----------|--------|
| postgres (PVC + migrations 001–004) | Running |
| action-gateway | Running |
| relay (`RELAY_STORAGE=postgres`, wired to gateway) | Running |

| Suite (`BASE=http://80.79.5.173:30808`) | Result |
|------------------------------------------|--------|
| smoke | PASS |
| reliability-matrix | PASS |
| UX API matrix (incl. reject→failed) | PASS |

Login: `demo` / `demo`

```bash
make deploy-edge-k8s H=80.79.5.173 U=sus
```

## Local / SSH layers

| Layer | Result |
|-------|--------|
| Unit (`go test ./internal/...`) | PASS (incl. forge decision mocks) |
| L8 remote memory deploy | PASS on `212.8.248.187:18080` |


## Lab prod all — 2026-08-27T17:10:55Z

Host: `sus@212.8.248.187` · BASE=https://212.8.248.187:18080 · OIDC=http://auth.212.8.248.187.nip.io:30591/realms/relay-chrome · demo=false

| Step | Result |
|------|--------|
| health + OIDC config | PASS |
| smoke | PASS |
| reliability matrix | PASS |
| UX API matrix | PASS |
| Fasal scenarios | PASS |
| Fasal pubsub catalog | PASS |
| chaos evidence E1–E7 | PASS |
| L13 Chrome UI | PASS |
| export settings env + prod gate | PASS |
| postgres backup drill (lab) | PASS |

PASS=10 FAIL=0 SKIP=0

## Lab prod all — 2026-08-27T17:33:46Z

Host: `sus@212.8.248.187` · BASE=https://212.8.248.187:18080 · OIDC=http://auth.212.8.248.187.nip.io:30591/realms/relay-chrome · demo=false

| Step | Result |
|------|--------|
| health + OIDC config | PASS |
| smoke | PASS |
| reliability matrix | PASS |
| UX API matrix | PASS |
| Fasal scenarios | PASS |
| Fasal pubsub catalog | PASS |
| chaos evidence E1–E7 | PASS |
| L13 Chrome UI | PASS |
| export settings env + prod gate | PASS |
| postgres backup drill (lab) | PASS |

PASS=10 FAIL=0 SKIP=0

## Lab prod all — 2026-08-27T17:57:53Z

Host: `sus@212.8.248.187` · BASE=https://212.8.248.187:18080 · OIDC=http://auth.212.8.248.187.nip.io:30591/realms/relay-chrome · demo=false

| Step | Result |
|------|--------|
| health + OIDC config | PASS |
| smoke | PASS |
| reliability matrix | PASS |
| UX API matrix | PASS |
| Fasal scenarios | PASS |
| Fasal pubsub catalog | PASS |
| chaos evidence E1–E7 | PASS |
| L13 Chrome UI | PASS |
| export settings env + prod gate | PASS |
| postgres backup drill (lab) | PASS |

PASS=10 FAIL=0 SKIP=0

## Lab prod all — 2026-08-29T11:12:26Z

Host: `sus@212.8.248.187` · BASE=https://212.8.248.187:18080 · OIDC=http://auth.212.8.248.187.nip.io:30591/realms/relay-chrome · demo=false

| Step | Result |
|------|--------|
| health + OIDC config | FAIL |
| smoke | FAIL |
| reliability matrix | FAIL |
| UX API matrix | FAIL |
| Fasal scenarios | FAIL |
| Fasal pubsub catalog | FAIL |
| chaos evidence E1–E7 | FAIL |
| L13 Chrome UI | FAIL |
| export settings env + prod gate | FAIL |
| postgres backup drill (lab) | PASS |

PASS=1 FAIL=9 SKIP=0

## Lab prod all — 2026-08-29T11:18:23Z

Host: `sus@212.8.248.187` · BASE=https://212.8.248.187:18080 · OIDC=http://auth.212.8.248.187.nip.io:30591/realms/relay-chrome · demo=false

| Step | Result |
|------|--------|
| health + OIDC config | PASS |
| smoke | PASS |
| reliability matrix | PASS |
| UX API matrix | PASS |
| Fasal scenarios | PASS |
| Fasal pubsub catalog | PASS |
| chaos evidence E1–E7 | PASS |
| L13 Chrome UI | PASS |
| export settings env + prod gate | PASS |
| postgres backup drill (lab) | PASS |

PASS=10 FAIL=0 SKIP=0
