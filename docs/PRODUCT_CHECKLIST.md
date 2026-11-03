# Zyvor Relay — product checklist

On-prem / edge reliability control plane. Cloud is optional.

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · **Module:** `github.com/zyvorai/relay/backend` · [NAMING.md](NAMING.md)

## Engines

| Engine | Status | Notes |
|--------|--------|-------|
| Relay Event | Done | Durable accept, idempotency, audit, DLQ |
| Relay Flow | Done | Accept→Notify→Ack→Act→Verify; workflow façade |
| Relay Notify | Done | Mocks in demo; **async multi-queue** + per-channel jobs; SMTP/SMS/WhatsApp/Slack/Teams; FCM (`FCM_BASE_URL` for lab stub) |
| Relay Action | Done | Idempotent intents + on-prem `cmd/action-gateway` |
| Relay Verify | Done | Never `verified` without evidence |
| Relay Audit | Done | Immutable timeline |

## Reliability mechanics

| Mechanism | Status |
|-----------|--------|
| Transactional outbox | Done — `002_outbox_inbox.sql` |
| Consumer inbox | Done |
| Action Gateway | Done |
| Multi-queue async workers (notify / escalate / act / outbox) | Done — kind-filtered `ClaimDueJobs`; `RELAY_*_WORKERS` |
| Per-channel notify jobs + severity `run_at` priority | Done |
| Pending-by-kind metrics + notify backlog alert | Done — `relay_jobs_pending` · `prometheus-rules` |
| Terminal-state protection (no worker regress) | Done |
| ReliabilityPolicy CRD + Fasal sample | Done |
| Optional Forge Decision Records (`decision_backend`) | Done — native default; forge opens DR for human freeze/attest |

## Multi-tenancy & security

| Item | Status |
|------|--------|
| Tenant registry (add/modify/purge/delete) | Done — [MULTI_TENANCY.md](MULTI_TENANCY.md) · migration `008_tenants.sql` |
| Per-tenant dispatch isolation (action targets, notify, verify probe, Forge) | Done |
| Superadmin role + tenant CRUD API/UI | Done |
| Category-scoped deploy (Apply) and purge | Done |
| Admin action audit trail | Done — migration `009_admin_audit.sql` |
| Token revocation (logout invalidates immediately) | Done — [SECURITY.md](SECURITY.md) · migration `010_revoked_tokens.sql` |
| Service-account API keys (machine ingest, revocable, hashed at rest) | Done — [SECURITY.md](SECURITY.md#api-keys) · migration `011_api_keys.sql` |
| Edge spool (`relay-agent`) and AWS IoT Events importer (`relayctl`) | Done — [EDGE_OFFLINE.md](EDGE_OFFLINE.md) · [AWS_IOT_EVENTS_MIGRATION.md](AWS_IOT_EVENTS_MIGRATION.md) |
| Approval tiers (single / dual / auto) and action impact preview | Done — [APPROVALS.md](APPROVALS.md) · migration `015_approvals.sql` |
| Automatic rollback on failed verification | Done — [ROLLBACK.md](ROLLBACK.md) · migration `013_compensation.sql` |
| Event retention, bulk export and per-policy payload schemas | Done — [DEPLOYMENT.md](DEPLOYMENT.md#data-retention-and-export) · [PAYLOAD_SCHEMAS.md](PAYLOAD_SCHEMAS.md) · migration `012_policy_payload_schema.sql` |
| Rate limiting (login / event ingestion / tenant creation) | Done — `internal/ratelimit` |
| Frontend test coverage (`api/client.js`, `AppContext.js`, purge flows) | Done — `frontend/tests/*.test.mjs` |
| Live API + Chrome UI verification (L14, L15) | Done — [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) · `scripts/multi-tenancy-test.sh` · `scripts/chrome-tenants-test.sh` |

## Platform (on-prem / edge first)

| Item | Status |
|------|--------|
| Edge SSH deploy (`deploy-remote.sh`) | Done |
| Docker Compose (memory / postgres / gateway) | Done |
| **k3s full stack** (`deploy-edge-k8s.sh`: Postgres + gateway + Relay) | Done — verified NodePort `:30808` |
| Private Kubernetes helpers (`deploy-k8s.sh`) | Done |
| Postgres + memory stores | Done |
| OpenAPI | Done |
| Operator console (complete UX) | Done — black Terminal UX — [UX.md](UX.md) |
| Admin **Settings** (full config UX) | Done — [UX_SETTINGS.md](UX_SETTINGS.md) · migration `006_settings.sql` |
| Remote customer handoff (no site visit) | Done — [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md) |
| Atlas storage integration (optional) | Done — [ATLAS_STORAGE.md](ATLAS_STORAGE.md) |
| Chrome UI regression (L13) | Done — `scripts/chrome-ui-test.sh` |
| Lab prod orchestrator | Done — `scripts/lab-prod-all.sh` + `scripts/lib/auth.sh` (OIDC) |
| Lab live notify stack | Done — `scripts/lab-notify-deploy.sh` (Mailpit + catcher) |
| Verification suite L0–L13 | Done — [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) |
| Decision backend scenarios (native + Forge) | Done — `scripts/decision-backend-scenarios.sh` |
| Docs: on-prem/edge plan | Done — `docs/ON_PREM_EDGE_PLAN.md` |
| GCP/GKE Terraform | Optional only — `infra/gcp/` |

## Product lines

> Never lose an accepted event. Never knowingly execute a critical action twice. Never call an action successful until verified.

| Posture | Status |
|---------|--------|
| **PoV Ready** | **Yes** — mock/stub adapters, demo login, L0–L13 lab green |
| **Lab Production Posture** | **Yes** — Zyvor `212` lab; [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · [TEST_RESULTS.md](../TEST_RESULTS.md) |
| **Customer Production Ready** | **No** until site P0 + signed evidence — [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) |

Site-level chaos and HA Postgres remain customer hardening gates — [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md).
