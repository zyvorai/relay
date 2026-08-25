# Zyvor Relay architecture

## Reliability contract

1. An event is acknowledged only after it is accepted by the Relay store.
2. Idempotency keys suppress duplicate logical events.
3. Durable jobs retain work that must be retried after a provider or worker failure.
4. Notification provider acceptance is tracked separately from operator acknowledgement.
5. Critical actions are durable intents; the **Action Gateway** persists Idempotency-Key before side effects.
6. Verification evidence is required before `verified`.
7. Every important transition is audited.
8. Publishes use a transactional outbox; consumers use an inbox.

## On-prem / edge topology (default)

```text
Field device / farm app / SCADA
          |
          v
   Relay API (edge VM, Docker, or private K8s)
          |
   memory or on-prem Postgres
          |
          +----> in-process bus (or optional cloud bus)
          |
          v
   worker leases (notify → escalate)
          |
          v
   SMTP / SMS / WhatsApp / Slack / Teams / mocks
          |
          v
    operator ACK (console or API)
          |
          v
  on-prem Action Gateway
          |
          v
  farm / irrigation / site controller
          |
          v
   verification telemetry → audit
```

## Control loop

```text
Accept → Notify → Ack → Act → Verify
```

Terminal: `escalated`, `failed`.

## Operator console

See [UX.md](UX.md). Live `/readyz`; SSE `/v1/stream` with poll fallback.

## Verification

[VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) · [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md)

## Failure domains

API/worker, data-store, event-bus, notification-provider, action/verification. Persist across domain boundaries before relying on the next domain.

## Optional cloud adapters

If `GCP_PROJECT_ID` / `FIREBASE_PROJECT_ID` are set, Relay can use Pub/Sub and FCM. They are **not** required for on-prem or edge.
