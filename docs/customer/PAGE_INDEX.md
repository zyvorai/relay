# Zyvor Revati — Complete page index

Every primary navigable dashboard route.

_Generated: 2026-08-29 · 12 routes_

Regenerate: `node scripts/customer-docs/generate-page-index.mjs`

## AUTH

| Page | Route | Purpose | Guide |
|------|-------|---------|-------|
| Login | `/login` | Sign in to the embedded operator console — demo credentials, API base URL, or OIDC SSO. | [Open](pages/auth/login.md) |

## CONSOLE

| Page | Route | Purpose | Guide |
|------|-------|---------|-------|
| Overview | `/dashboard` | Control-loop integrity — metrics, attention strip, recent events, provider snapshot, one-click simulate. | [Open](pages/console/dashboard.md) |
| Events | `/events` | Filterable event ledger with five-stage rail (Accept → Notify → Ack → Act → Verify) on every card. | [Open](pages/console/events.md) |
| Event detail | `/event-detail` | Operator decisions, deliveries, actions, verification evidence, and immutable forensic timeline for one event. | [Open](pages/console/event-detail.md) |
| DLQ | `/dlq` | Dead-lettered jobs past max attempts — replay or resolve before the loop recovers. | [Open](pages/console/dlq.md) |
| Categories | `/categories` | Generic onboarding templates — Apply creates policy + action target (+ optional relay-edge family) in one step. | [Open](pages/console/categories.md) |
| Policies | `/policies` | Admin-editable reliability contracts — match, channels, ACK, escalation, approval, verify. | [Open](pages/console/policies.md) |
| Providers | `/providers` | Notification / bus dependency health — replaceable providers separate from ACK and verified action state. | [Open](pages/console/providers.md) |
| Simulator | `/simulator` | Admin-editable scenario library and manual Accept — prove the loop without waiting for production traffic. | [Open](pages/console/simulator.md) |

## ADMIN

| Page | Route | Purpose | Guide |
|------|-------|---------|-------|
| Settings | `/settings` | Per-tenant and process config — act/notify/verify/OIDC/JWT live; storage/TLS/listen/workers/demo need restart. | [Open](pages/admin/settings.md) |
| Onboarding | `/onboarding` | Admin-only first-run — define event types and reliability contract when a tenant has no policies/scenarios. | [Open](pages/admin/onboarding.md) |

## SUPERADMIN

| Page | Route | Purpose | Guide |
|------|-------|---------|-------|
| Tenants | `/tenants` | Superadmin-only tenant registry — create, edit, purge, delete isolated tenants. | [Open](pages/superadmin/tenants.md) |

## Related

- [Customer docs home](README.md)
- [Page-by-page guides](pages/README.md)
