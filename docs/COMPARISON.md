# Zyvor Relay vs open-source neighbors

**Product:** Zyvor Relay · **Repo:** [zyvorai/relay](https://github.com/zyvorai/relay)

Relay is an **edge reliability control plane**: Accept → Notify → Ack → Act → Verify, with three product laws — never lose an accepted event; never knowingly double-execute a critical action; never mark `verified` without evidence.

Open-source neighbors cover **slices**. They do **not** fill Relay’s loop. This page maps each “Gap vs Relay” to how we fill it.

```text
OnCall / Alertmanager / Keep / ntfy  →  notify + ack only
Temporal / Conductor / Argo          →  durable steps / batch only
NATS / Kafka / Debezium              →  transport / CDC only
ThingsBoard / Ditto / Node-RED / HA  →  device act without three nevers
OPA / Forge DR                       →  approve / freeze only
                    ↓
              Zyvor Relay loop
```

## Gap → fill matrix

### On-call / notify / ack

| Neighbor | Gap they leave | Relay fills with | Status |
|----------|----------------|------------------|--------|
| [Grafana OnCall](https://github.com/grafana/oncall) | No Act→Verify / controller idempotency | Action Gateway + Idempotency-Key + verify probe | Shipped |
| [Alertmanager](https://github.com/prometheus/alertmanager) | No approve→physical act→telemetry verify | Ack + Act + `verification_probe`; **Alertmanager → Accept webhook** | Shipped + [examples/alertmanager-webhook](../examples/alertmanager-webhook) |
| [Keep](https://github.com/keephq/keep) | Not an edge Action Gateway loop | Edge deploy + [fasaljet-adapter](../examples/fasaljet-adapter); Keep = upstream only | Shipped |
| [ntfy](https://github.com/binwiederhier/ntfy) / [Apprise](https://github.com/caronc/apprise) | Delivery only | Multi-channel notify + escalate + multi-queue; optional **ntfy provider** (`NTFY_URL`) | Shipped |

### Durable workflow

| Neighbor | Gap they leave | Relay fills with | Status |
|----------|----------------|------------------|--------|
| [Temporal](https://github.com/temporalio/temporal) | Build Notify/Act/Verify yourself | Packaged job kinds, leases, DLQ, backoff — **Relay jobs are the loop** | Shipped (Temporal adapter optional, not required) |
| [Cadence](https://github.com/cadence-workflow/cadence) | Same | Same | Shipped |
| [Conductor](https://github.com/conductor-oss/conductor) / Orkes | Generic BPM | Farm-shaped policies + Fasal scenarios | Shipped (no Conductor port) |
| [Argo Workflows](https://github.com/argoproj/argo-workflows) | Batch DAGs | Operator ack→controller, not CI jobs | Explicit non-goal |

### Events / outbox / messaging

| Neighbor | Gap they leave | Relay fills with | Status |
|----------|----------------|------------------|--------|
| [NATS JetStream](https://github.com/nats-io/nats-server) | Transport only | Outbox + inbox + control-loop jobs (mock bus default) | Shipped |
| [Kafka](https://github.com/apache/kafka) + outbox libs | Infra, not Ack→Act→Verify | Same + optional GCP Pub/Sub | Shipped |
| [Debezium](https://github.com/debezium/debezium) | CDC ≠ ops plane | Accept is ops ingress | Do not adopt as core |

### IoT / edge actuation

| Neighbor | Gap they leave | Relay fills with | Status |
|----------|----------------|------------------|--------|
| [ThingsBoard](https://github.com/thingsboard/thingsboard) | Soft three-nevers | Product laws + verify gate; prod **requires** `RELAY_VERIFY_PROBE_URL` | Shipped |
| [Eclipse Ditto](https://github.com/eclipse-ditto/ditto) | Twin API ≠ ops loop | Relay = ops; Ditto/ThingsBoard URL can be an Act target | Doc + contract |
| [Node-RED](https://github.com/node-red/node-red) | Fragile leased jobs / DLQ | Leased jobs, DLQ, Action Gateway | Shipped |
| [Home Assistant](https://github.com/home-assistant/core) | Consumer home | Multi-tenant farm reliability | Explicit non-goal |

### Policy / human gate

| Neighbor | Gap they leave | Relay fills with | Status |
|----------|----------------|------------------|--------|
| [OPA](https://github.com/open-policy-agent/opa) / Gatekeeper | Approve/deny only | Notify + ack + act + verify around the decision | Shipped (OPA optional pre-approve = P3) |
| Forge Decision Records | Freeze/attest only | `decision_backend=forge` then Action Gateway still acts | Shipped complementary |

## In-repo mechanics (glue you don’t assemble)

| Gap | Artifact |
|-----|----------|
| Accept loses work on crash | Durable store + transactional outbox |
| Notify blocks Act under flood | Multi-queue workers · [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume) |
| SMS failure blocks FCM | Per-channel `notify_initial` jobs |
| Double irrigation command | [ACTION_GATEWAY_CONTRACT.md](ACTION_GATEWAY_CONTRACT.md) |
| “Success” without telemetry | `RELAY_VERIFY_PROBE_URL` / `data.verification_probe` (demo delay = PoV only) |
| Paging tools don’t feed Relay | [examples/alertmanager-webhook](../examples/alertmanager-webhook) |
| Ops blind after PoV | Prometheus rules + `relay_jobs_pending` |
| Staging controller | [examples/fasaljet-adapter](../examples/fasaljet-adapter) |
| Honest release posture | [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) |

## Still open (not claimed)

| Gap | Why open |
|-----|----------|
| Live FasalJet credentials | Customer-owned; adapter `FASALJET_MODE=live` + [FASALJET_WEEK2.md](FASALJET_WEEK2.md) |
| HA Postgres / Patroni | Optional [k8s/ha/](../k8s/ha/); default edge = single PVC |
| Contractual 99.99% SLO | Explicitly out — ops targets only: [OPERATIONAL_SLO.md](OPERATIONAL_SLO.md) |
| Chaos E8–E10 multi-node k3s | [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) follow-up |

OIDC browser redirect (Expo web) — PKCE + `/v1/auth/oidc/callback` when `RELAY_OIDC_REDIRECT_URI` is set (native still uses paste-token) — **shipped**, not open; see [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md).

## When to use Relay vs glue

- **Use Relay** when operators must approve physical farm/site actions and prove outcome on-prem/edge without assembling OnCall + Temporal + IoT RPC.
- **Use neighbors** when you only need paging, generic workflows, or device twins without the full three-never loop.
- **Compose**: Alertmanager/OnCall → webhook → Relay Accept → … → Action Gateway → telemetry probe.

Related: [ARCHITECTURE.md](ARCHITECTURE.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) · [brand/](brand/)
