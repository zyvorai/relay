# Page-by-page guides

Each guide follows: Purpose → When to use it → How to get there → Operate from the console (UX) → Related pages.

Every route is also listed in the [complete page index](../PAGE_INDEX.md).

## Admin

| Page | What it covers |
|------|----------------|
| [Onboarding](admin/onboarding.md) | Admin-only first-run — define event types and reliability contract when a tenant has no policies/scenarios. |
| [Settings](admin/settings.md) | Per-tenant and process config — act/notify/verify/OIDC/JWT live; storage/TLS/listen/workers/demo need restart. |

## Auth

| Page | What it covers |
|------|----------------|
| [Login](auth/login.md) | Sign in to the embedded operator console — demo credentials, API base URL, or OIDC SSO. |

## Console

| Page | What it covers |
|------|----------------|
| [Categories](console/categories.md) | Generic onboarding templates — Apply creates policy + action target (+ optional relay-edge family) in one step. |
| [Overview](console/dashboard.md) | Control-loop integrity — metrics, attention strip, recent events, provider snapshot, one-click simulate. |
| [DLQ](console/dlq.md) | Dead-lettered jobs past max attempts — replay or resolve before the loop recovers. |
| [Event detail](console/event-detail.md) | Operator decisions, deliveries, actions, verification evidence, and immutable forensic timeline for one event. |
| [Events](console/events.md) | Filterable event ledger with five-stage rail (Accept → Notify → Ack → Act → Verify) on every card. |
| [Policies](console/policies.md) | Admin-editable reliability contracts — match, channels, ACK, escalation, approval, verify. |
| [Providers](console/providers.md) | Notification / bus dependency health — replaceable providers separate from ACK and verified action state. |
| [Simulator](console/simulator.md) | Admin-editable scenario library and manual Accept — prove the loop without waiting for production traffic. |

## Superadmin

| Page | What it covers |
|------|----------------|
| [Tenants](superadmin/tenants.md) | Superadmin-only tenant registry — create, edit, purge, delete isolated tenants. |

---

12 guides. Regenerate: `node scripts/customer-docs/generate-guide-index.mjs`.
