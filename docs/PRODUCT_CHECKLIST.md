# Zyvor Relay — product checklist

On-prem / edge reliability control plane. Cloud is optional.

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · **Module:** `github.com/zyvorai/relay/backend` · [NAMING.md](NAMING.md)

## Engines

| Engine | Status | Notes |
|--------|--------|-------|
| Relay Event | Done | Durable accept, idempotency, audit, DLQ |
| Relay Flow | Done | Accept→Notify→Ack→Act→Verify; workflow façade |
| Relay Notify | Done | Mocks default; **async multi-queue** + per-channel jobs; SMTP/SMS/WhatsApp/Slack/Teams; optional FCM |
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

## Platform (on-prem / edge first)

| Item | Status |
|------|--------|
| Edge SSH deploy (`deploy-remote.sh`) | Done |
| Docker Compose (memory / postgres / gateway) | Done |
| **k3s full stack** (`deploy-edge-k8s.sh`: Postgres + gateway + Relay) | Done — verified NodePort `:30808` |
| Private Kubernetes helpers (`deploy-k8s.sh`) | Done |
| Postgres + memory stores | Done |
| OpenAPI | Done |
| Operator console (complete UX) | Done — Apple.com blue + iPhone 17 palette — [UX.md](UX.md) |
| Admin **Settings** (full config UX) | Done — [UX_SETTINGS.md](UX_SETTINGS.md) · migration `006_settings.sql` |
| Remote customer handoff (no site visit) | Done — [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md) |
| Atlas storage integration (optional) | Done — [ATLAS_STORAGE.md](ATLAS_STORAGE.md) |
| Chrome UI regression (L13) | Done — `scripts/chrome-ui-test.sh` |
| Verification suite L0–L13 | Done — [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) |
| Decision backend scenarios (native + Forge) | Done — `scripts/decision-backend-scenarios.sh` |
| Docs: on-prem/edge plan | Done — `docs/ON_PREM_EDGE_PLAN.md` |
| GCP/GKE Terraform | Optional only — `infra/gcp/` |

## Product lines

> Never lose an accepted event. Never knowingly execute a critical action twice. Never call an action successful until verified.

| Posture | Status |
|---------|--------|
| **PoV Ready** | **Yes** — mock/stub adapters, demo login, L0–L11 lab green |
| **Production Ready** | **No** until [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) gates pass |

Site-level chaos and HA Postgres remain hardening gates — [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md).
