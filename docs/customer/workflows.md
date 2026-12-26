# Common workflows

## Prove Accept → Verify in the console

1. [Login](pages/auth/login.md)
2. [Onboarding](pages/admin/onboarding.md) or [Categories](pages/console/categories.md) → **Apply**
3. [Simulator](pages/console/simulator.md) → **Run scenario**
4. [Events](pages/console/events.md) → [Event detail](pages/console/event-detail.md) → Acknowledge / **Approve & execute**
5. Confirm **Verified** on Overview metrics

## Critical event with Act (pubsub / edge)

1. Publish a critical type via relay-pubsub or relay-edge (JWT aligned).
2. Revati Accept → Notify → awaiting ack.
3. Operator **Approve & execute** on Event detail.
4. Revati POSTs Action Gateway → executed → Verify.

## Advisory (notify-only)

Match an advisory policy (no Act) — confirm notify/ack without execute.

## Clear the DLQ

1. [DLQ](pages/console/dlq.md) → **Replay** after fixing targets, or **Resolve** to drop.
2. Re-check [Providers](pages/console/providers.md) and [Settings](pages/admin/settings.md) act URLs.

## Related

- [Getting Started](getting-started.md)
- [Using the Dashboard](using-the-dashboard.md)
