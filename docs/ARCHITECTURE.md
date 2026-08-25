# Zyvor Relay architecture

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · **Module:** `github.com/zyvorai/relay/backend` · [NAMING.md](NAMING.md)

## Reliability contract

1. An event is acknowledged only after it is accepted by the Relay store.
2. Idempotency keys suppress duplicate logical events.
3. Durable jobs retain work that must be retried after a provider or worker failure.
4. Notification provider acceptance is tracked separately from operator acknowledgement.
5. Critical actions are durable intents; the **Action Gateway** persists Idempotency-Key before side effects.
6. Verification evidence is required before `verified`.
7. Every important transition is audited.
8. Publishes use a transactional outbox; consumers use an inbox.
9. Terminal states (`failed`, `verified`) are not overwritten by worker races (e.g. reject stays failed).
10. Job retries use `domain.BackoffDuration` (2s→60s) via `jobs.run_at` — equivalent to Downloads’ event `next_attempt_at` without a separate event-row claim model.
11. Accept auto-assigns `correlation_id` when omitted; it is carried on outbox attributes and structured logs.

## Control loop

```text
Accept → Notify → Ack → Act → Verify
```

Terminal variants: `escalated` (ACK window exhausted), `failed` (reject / critical DLQ).

### Approval backends (native vs Forge)

Policies with `require_approval` choose how the human decision is recorded:

| `decision_backend` | Behavior |
|--------------------|----------|
| **`native`** (default) | Operator `approve` on Relay creates the Action Intent immediately. No Forge dependency. |
| **`forge`** | Operator `approve` opens a Forge **Decision Record** (evidence + AI recommendation). Event stays `awaiting_decision` until a human **freezes/attests** in Forge. Only `Frozen` + `Approved` proceeds to Act via the Action Gateway. Rejected/Noted → `failed`. |

Forge never executes the farm action — Relay Action Gateway still acts. AI does not decide; it recommends. Configure:

```text
RELAY_FORGE_BASE_URL=http://forge-api-gateway:8000
RELAY_FORGE_API_KEY=…
```

If `decision_backend=forge` and Forge is unset, approval fails closed (no act). Native mode never calls Forge.

Idempotent create key: `relay/<tenant>/<eventID>/approve` (`clientRequestId`).
## On-prem / edge topology (default)

### k3s durable stack (recommended)

```text
Field device / farm app / SCADA
          |
          v
   Relay  (Deployment, NodePort :30808)
          |
          +----→ Postgres (PVC, migrations 001–004)
          |
          +----→ in-process bus (mock)
          |
          v
   worker leases (notify → escalate)
          |
          v
   SMTP / SMS / WhatsApp / Slack / Teams / mocks
          |
          v
    operator ACK (console or API)  ·  reject → failed
          |
          v
  Action Gateway  (:8090, Idempotency-Key store)
          |
          v
  farm / irrigation / site controller
          |
          v
   verification telemetry → audit
```

### Single-binary edge VM

Same loop with memory store (or LAN Postgres) and optional co-located Action Gateway process — see [DEPLOYMENT.md](DEPLOYMENT.md).

## Operator console

React Native / Expo command center — [UX.md](UX.md). Live `/readyz`; SSE `/v1/stream` with poll fallback.

## Verification

[VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) · [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) · [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md)

| Layer | Proof |
|-------|--------|
| L5–L7 | smoke / matrix / UX API |
| L8 | SSH memory deploy |
| L9 | k3s Postgres + gateway + Relay E2E |

## Failure domains

API/worker, data-store, event-bus, notification-provider, action/verification. Persist across domain boundaries before relying on the next domain.

## Optional cloud adapters

If `GCP_PROJECT_ID` / `FIREBASE_PROJECT_ID` are set, Relay can use Pub/Sub and FCM. They are **not** required for on-prem or edge.
