# Zyvor Relay — product checklist vs ChatGPT plan

Status of the reliability control plane described in the Fasal/Zyvor Relay product design.

## Engines

| Engine | Status | Notes |
|--------|--------|-------|
| Relay Event | Done | Durable accept, idempotency, audit, DLQ jobs |
| Relay Flow | Done | Accept→Notify→Ack→Act→Verify + leased jobs; `internal/workflow` façade + Temporal swap-in stub |
| Relay Notify | Done | FCM HTTP v1, SMS/WhatsApp webhooks, SMTP, Slack, Teams, mocks |
| Relay Action | Done | Idempotent intents + **`cmd/action-gateway`** persists `Idempotency-Key` before side effects |
| Relay Verify | Done | Verification records; never `verified` without evidence |
| Relay Audit | Done | Immutable timeline per event |

## Reliability mechanics

| Mechanism | Status |
|-----------|--------|
| Transactional outbox (`relay_outbox`) | Done — migration `002_outbox_inbox.sql` |
| Consumer inbox dedupe (`relay_inbox`) | Done — Pub/Sub push uses ClaimInbox |
| Effectively-once Action Gateway | Done — `backend/cmd/action-gateway` |
| Fasal ReliabilityPolicy sample | Done — `docs/fasal-critical-policy.yaml` |
| ReliabilityPolicy CRD | Done — `k8s/crd-reliabilitypolicy.yaml` |

## Platform

| Item | Status |
|------|--------|
| GKE manifests (3 replicas, PDB, HPA, topology, NetworkPolicy, non-root, probes, metrics) | Done |
| Terraform Pub/Sub + WI + FCM IAM | Done |
| Postgres + memory stores | Done |
| OpenAPI | Done (incl. `/readyz`, `/metrics`, SSE, OIDC, timeline) |
| React Native / Expo console (complete UX: Overview, Events, Detail, Policies, Providers, Simulator, Login) | Done — see `docs/UX.md` |
| Smoke + reliability matrix (incl. disease-critical) | Done |
| UX API matrix (`scripts/ux-api-matrix.sh`) | Done |
| Full verify orchestrator (`scripts/verify-all.sh`, L0–L8) | Done |
| Remote deploy (`scripts/deploy-remote.sh`) | Done — verified on `sus@80.79.5.173` |
| Docs (README, UX, Architecture, Deployment, Verification) | Done |

## Product lines (not contractual SLOs yet)

> Never lose an accepted event. Never knowingly execute a critical action twice. Never call an action successful until the expected outcome is verified.

Live GCP chaos (multi-zone, Cloud SQL interrupt, real FCM) remains a hardening gate before SLA language — see `docs/RELIABILITY_TEST_PLAN.md`.
