# Zyvor Relay — product checklist

On-prem / edge reliability control plane. Cloud is optional.

## Engines

| Engine | Status | Notes |
|--------|--------|-------|
| Relay Event | Done | Durable accept, idempotency, audit, DLQ |
| Relay Flow | Done | Accept→Notify→Ack→Act→Verify; workflow façade |
| Relay Notify | Done | Mocks default; SMTP, SMS/WhatsApp, Slack, Teams; optional FCM |
| Relay Action | Done | Idempotent intents + on-prem `cmd/action-gateway` |
| Relay Verify | Done | Never `verified` without evidence |
| Relay Audit | Done | Immutable timeline |

## Reliability mechanics

| Mechanism | Status |
|-----------|--------|
| Transactional outbox | Done — `002_outbox_inbox.sql` |
| Consumer inbox | Done |
| Action Gateway | Done |
| ReliabilityPolicy CRD + Fasal sample | Done |

## Platform (on-prem / edge first)

| Item | Status |
|------|--------|
| Edge SSH deploy (`deploy-remote.sh`) | Done |
| Docker Compose (memory / postgres / gateway) | Done |
| Private Kubernetes (`deploy-k8s.sh`, no cloud IAM) | Done |
| Postgres + memory stores | Done |
| OpenAPI | Done |
| Operator console (complete UX) | Done — `docs/UX.md` |
| Verification suite L0–L8 | Done — `docs/VERIFICATION_SUITE.md` |
| Docs: on-prem/edge plan | Done — `docs/ON_PREM_EDGE_PLAN.md` |
| GCP/GKE Terraform | Optional only — `infra/gcp/` |

## Product lines

> Never lose an accepted event. Never knowingly execute a critical action twice. Never call an action successful until verified.

Site-level chaos and HA Postgres remain hardening gates — `docs/RELIABILITY_TEST_PLAN.md`.
