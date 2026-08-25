# Zyvor Relay vs open-source neighbors

**Product:** Zyvor Relay · **Repo:** [zyvorai/relay](https://github.com/zyvorai/relay)

Relay is an **edge reliability control plane**: Accept → Notify → Ack → Act → Verify, with three product laws — never lose an accepted event; never knowingly double-execute a critical action; never mark `verified` without evidence.

There is no open-source drop-in twin. Teams usually glue several projects. This page maps neighbors and which Relay gaps we closed in-repo.

## Landscape

| Neighbor | Overlap | What Relay still owns |
|----------|---------|------------------------|
| Grafana OnCall / Alertmanager | Notify, escalate, ack | Act Gateway + Verify evidence |
| Temporal / Cadence / Conductor | Durable retries, human tasks | Packaged farm/edge control loop + Action Gateway contract |
| NATS / Kafka + outbox libs | Durable messaging | Job leases, DLQ ops, notify/act/verify semantics |
| ThingsBoard / Eclipse Ditto / Node-RED | Telemetry, device commands | Idempotent Act + “never verified without evidence” |
| ntfy / Apprise | Channel delivery | Policy, ack, escalate, act, verify |

## Gaps closed in this repo (vs “glue it yourself”)

| Gap | In Relay |
|-----|----------|
| Accept loses work on crash | Durable store + transactional outbox |
| Notify blocks Act under flood | Multi-queue workers (`RELAY_NOTIFY_WORKERS`, …) · [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume) |
| SMS failure blocks FCM | Per-channel `notify_initial` jobs |
| Double irrigation command | Action Gateway `Idempotency-Key` · [ACTION_GATEWAY_CONTRACT.md](ACTION_GATEWAY_CONTRACT.md) |
| “Success” without telemetry | HTTP verification probe / `RELAY_VERIFY_PROBE_URL` (demo delay is PoV-only) |
| Ops blind after PoV | Prometheus rules + `relay_jobs_pending` |
| No staging controller | [examples/fasaljet-adapter](../examples/fasaljet-adapter) |
| Honest release posture | [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) — PoV Ready yes · Production Ready no until gates |

## Gaps still open (not claimed)

| Gap | Why open |
|-----|----------|
| Live FasalJet credentials | Customer Week-2; adapter contract is shipped |
| HA Postgres / Patroni | Hardening gate — single PVC is PoV-class |
| Full OIDC browser redirect in Expo console | API token exchange + fixture JWKS only |
| Contractual 99.99% SLO | Explicitly out of product claim |
| Chaos E8–E10 on multi-node k3s | Documented follow-up in [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) |

## When to use Relay vs glue

- **Use Relay** when operators must approve physical farm/site actions and prove outcome on-prem/edge without assembling OnCall + Temporal + IoT RPC.
- **Use neighbors** when you only need paging (OnCall), generic workflows (Temporal), or device twins (Ditto) without the full three-never loop.

Related: [ARCHITECTURE.md](ARCHITECTURE.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md)
