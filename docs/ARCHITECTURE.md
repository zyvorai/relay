# Zyvor Relay architecture

## Reliability contract

Relay is optimized for correctness under partial failure rather than headline latency:

1. An event is acknowledged only after it is accepted by the Relay store.
2. Idempotency keys suppress duplicate logical events.
3. Durable jobs retain work that must be retried after a provider or worker failure.
4. Notification provider acceptance is tracked separately from operator acknowledgement.
5. Critical actions are represented as durable action intents.
6. Every outbound action carries an Idempotency-Key. The target **Action Gateway** (`cmd/action-gateway`) must persist it before performing a physical side effect.
7. An executed action is not equivalent to a verified outcome. Relay closes the control loop only after verification evidence is recorded.
8. Every important state transition emits an audit entry.
9. Publishes use a **transactional outbox**; consumers use an **inbox** to avoid poisoned retries (accept before claim where required).

## Control loop

```text
Accept → Notify → Ack → Act → Verify
```

Terminal variants: `escalated` (ACK window exhausted), `failed` (reject / critical DLQ).

## GCP deployment

```text
Fasal device/application event
          |
          v
    Relay API on GKE
          |
   event + job + audit + outbox
          |
   Cloud SQL Postgres
          |
          +----> Pub/Sub event backbone
          |
          v
    Relay worker lease
          |
          v
   FCM / SMS / email / Slack / Teams
          |
          v
    ACK / approval / reject
          |
          v
  Idempotent Action Gateway
          |
          v
 farm/enterprise controller
          |
          v
 verification telemetry
          |
          v
      audit ledger
```

## Operator console

React Native / Expo command center (see [UX.md](UX.md)): Overview, Events, Event detail, Policies, Providers, Simulator. Live readiness via `/readyz`; event stream via authenticated SSE `/v1/stream` with poll fallback.

## Verification layers

Unit → Postgres → Frontend → Manifests → Smoke → Reliability matrix → UX API → Remote deploy. Orchestrator: `scripts/verify-all.sh` ([VERIFICATION_SUITE.md](VERIFICATION_SUITE.md)).

## Failure domains

Relay distinguishes five failure classes: API/worker process failure, data-store failure, event-bus failure, notification-provider failure, and action/verification failure. A state that crosses a failure domain is persisted before Relay relies on the next domain.

## Why not claim universal exactly-once

A distributed chain that includes Pub/Sub, FCM, a mobile device, a human and a physical controller cannot honestly be reduced to one universal exactly-once guarantee. Relay instead combines durable acceptance, duplicate suppression, durable workflow jobs, provider-specific retries, and idempotent action execution to produce effectively-once side effects where the downstream target participates in the idempotency contract.
