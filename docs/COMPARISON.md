# Zyvor Relay vs open-source neighbors

**Product:** Zyvor Relay · **Repo:** [zyvorai/relay](https://github.com/zyvorai/relay)

Relay is an **edge reliability control plane**: Accept → Notify → Ack → Act → Verify, with three product laws — never lose an accepted event; never knowingly double-execute a critical action; never mark `verified` without evidence.

Neighbors cover **slices**. None we know of fills Relay's whole loop, in particular the last step: checking that the real-world effect happened. This page says where each neighbor stops and what Relay does about it. It also says where Relay does **not** compete.

**How to read the status columns.** *Shipped* means it is in the repository, covered by tests, and exercised by a script in CI. *Planned* means not built. Statements about other products are taken from their own documentation or from the sources linked below; vendor-written sources are marked, and a claim we could not confirm is left out rather than softened. Check a vendor's current docs before relying on a row. Last reviewed 4 November 2026.

```text
PagerDuty / incident.io / Rootly     →  page, coordinate and resolve people (cloud)
GoAlert / Alertmanager / Keep / ntfy →  notify + ack only
Svix / Hookdeck / Convoy             →  deliver webhooks reliably
Temporal / Inngest / Restate         →  durable code (build the loop yourself)
AWS IoT Events / ThingsBoard / Node-RED → device logic without the three nevers
NATS / Kafka / Debezium              →  transport / CDC only
OPA / Forge DR                       →  approve / freeze only
                    ↓
              Zyvor Relay loop
```

## Where Relay is different

1. **It checks the effect.** After an approved action runs, Relay probes telemetry and records evidence (several probes with a quorum, and a time the reading must hold). It does not mark an event `verified` without it. If an executed action fails verification, a declared rollback runs automatically, with its own idempotency key.
2. **It will not double-execute.** Actions go through a gateway contract with an `Idempotency-Key`; the dry-run shows what would be touched and whether rollback exists before anyone approves.
3. **It runs on your edge.** One binary with the console embedded, a Postgres or in-memory store, and an edge spool that keeps accepting events while the central Relay is down and forwards them later with the same keys, so a replay cannot duplicate.
4. **It treats agents as untrusted.** An `agent` role can propose but never approve or run; the MCP server has no approve or execute tool; event text is labelled as untrusted data.

## What Relay ships against the 2026 table-stakes list

| Capability | Status | Where |
|------------|--------|-------|
| Service accounts / API keys (hashed, scoped, revocable) | Shipped | [AGENTS.md](AGENTS.md), Settings |
| Schedules, rotations, overrides, teams, escalation to whoever is on call | Shipped | [ONCALL.md](ONCALL.md) |
| Silences, maintenance windows, grouping of repeats, inhibition | Shipped | [NOISE_CONTROL.md](NOISE_CONTROL.md) |
| Acknowledge from a notification link or SMS reply (acknowledge only) | Shipped | [REPLY_TO_ACK.md](REPLY_TO_ACK.md) |
| Signed outbound webhooks (Standard Webhooks), retries, DLQ, replay | Shipped | [WEBHOOKS.md](WEBHOOKS.md), [REPLAY.md](REPLAY.md) |
| Native Alertmanager and Grafana receivers | Shipped | [ALERT_RECEIVERS.md](ALERT_RECEIVERS.md) |
| Go, TypeScript and Python clients; `relayctl` | Shipped (in the repo; not published to package registries) | [SDKS.md](SDKS.md) |
| W3C `traceparent` propagation; MTTA, MTTR and rate insights | Shipped | [INSIGHTS_AND_TRACING.md](INSIGHTS_AND_TRACING.md) |
| MCP server for agents | Shipped (stdio only) | [AGENTS.md](AGENTS.md) |
| AWS IoT Events importer | Shipped (translates a documented subset) | [AWS_IOT_EVENTS_MIGRATION.md](AWS_IOT_EVENTS_MIGRATION.md) |
| OTLP export of traces and metrics | **Planned** (propagation only today) | |
| AI triage / summarisation of incidents | **Planned**, not started | |
| PagerDuty import, iCal feeds, per-user quiet hours | **Planned** | |
| Multi-layer schedule builder in the console | **Planned** (the API accepts layers; the console builds one) | |
| Wildcard policy matching (policies match an exact event type) | **Planned** | |
| Sampled review of auto-approved actions | **Planned** | [APPROVALS.md](APPROVALS.md) |

## Commercial incident and on-call products

| Product | What it is built for | Where it stops, relative to Relay | Relay's position |
|---------|---------------------|-----------------------------------|------------------|
| [PagerDuty](https://www.pagerduty.com/) | Paging, schedules, alert grouping, and an AI "SRE Agent" announced for Spring 2026 (vendor source) | Cloud service centred on people responding to alerts; we found nothing in its documentation about verifying a physical or real-world outcome | Relay does not have an AI responder. It adds approval-gated action and verified outcome, and runs on-prem |
| [incident.io](https://incident.io/) and [Rootly](https://rootly.com/) | Slack-native incident response, AI-assisted (vendor-written comparisons) | Same shape: coordinating people in chat | Relay has no Slack-native incident workflow; its Slack support is notification with a link button |
| [GoAlert](https://github.com/target/goalert) | Self-hosted on-call; open source | Needs your own SMS/voice provider; no runbook execution or verification (per a third-party comparison) | Relay has comparable schedules and escalation, and adds the Act and Verify steps |
| Grafana OnCall OSS | Self-hosted on-call | Archived by Grafana on 24 March 2026 and its cloud SMS/push connection ended ([Grafana docs](https://grafana.com/docs/oncall/latest/set-up/open-source/)) | If you ran it, Relay is a self-hosted option, though there is no importer for its data |
| Opsgenie | Atlassian paging product | One vendor source reports it is being sunset; we could not confirm a date and give none | Not compared |

Relay does **not** match these products on: phone-call paging out of the box (SMS and voice need your own provider), mobile apps with rich push, status pages, post-incident reviews, SSO breadth, or integrations catalogue size.

## Webhook delivery platforms

| Product | Strength | Gap relative to Relay | Relay's position |
|---------|----------|-----------------------|------------------|
| [Svix](https://www.svix.com/), [Hookdeck](https://hookdeck.com/), [Convoy](https://github.com/frain-dev/convoy) | Signing, retries, logs, replay, SDKs, portals for your customers (vendor-written overview) | Aimed at delivering webhooks, not at approval or verification | Relay signs outbound webhooks to the Standard Webhooks scheme and retries through the same jobs and DLQ, but has no customer-facing portal and no hosted edge. Use Svix or Hookdeck if delivery to many third parties is your problem |

## Durable-execution frameworks

| Product | Strength | Gap relative to Relay | Relay's position |
|---------|----------|-----------------------|------------------|
| [Temporal](https://temporal.io/), [Inngest](https://www.inngest.com/), [Restate](https://restate.dev/) | Durable code, with human-in-the-loop primitives being added | A framework you program; notify, acknowledge, act and verify are yours to build | Relay is the packaged loop with a console. If you need arbitrary workflows, use one of these; Relay does not run user code |

## AWS IoT Events

AWS ended support for AWS IoT Events on 20 May 2026 and stopped taking new customers on 20 May 2025 ([AWS notice](https://docs.aws.amazon.com/iotevents/latest/developerguide/iotevents-end-of-support.html)). `relayctl import aws-iot-events` turns a detector model into Relay policies. It does not evaluate conditions (your sender now owns them), and it has no variables or timers, data sinks, or per-device state; each is listed in the import report and in [AWS_IOT_EVENTS_MIGRATION.md](AWS_IOT_EVENTS_MIGRATION.md). Treat the output as a starting point to review, not a finished migration.

## Agent approval gates

Practitioner guidance on approving agent actions agrees on a few points: gate before the side effect, make the action idempotent, show the impact, and avoid rubber-stamping (these are blog posts, not standards). Relay's version: an agent key can only propose; approval tiers (`auto`, `single`, `dual`) per policy; a dry-run preview of affected targets and whether rollback exists. Sampled review of auto-approved actions is **planned, not built** ([APPROVALS.md](APPROVALS.md)). Relay does not rate the risk of an agent's request for you; the tier is whatever the policy says.

## Open-source neighbors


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

See also the **Planned** rows above.

| Gap | Why open |
|-----|----------|
| Live FasalJet credentials | Customer-owned; adapter `FASALJET_MODE=live` + [FASALJET_WEEK2.md](FASALJET_WEEK2.md) |
| HA Postgres / Patroni | Optional [k8s/ha/](../k8s/ha/); default edge = single PVC |
| Per-process rate limiting is not shared across replicas | Fix before advertising multi-replica HA |
| Contractual 99.99% SLO | Explicitly out — ops targets only: [OPERATIONAL_SLO.md](OPERATIONAL_SLO.md) |
| Chaos E8–E10 multi-node k3s | [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) follow-up |

OIDC browser redirect (Expo web) — PKCE + `/v1/auth/oidc/callback` when `RELAY_OIDC_REDIRECT_URI` is set (native still uses paste-token) — **shipped**, not open; see [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md).

## When to use Relay vs glue

- **Use Relay** when operators must approve physical farm/site actions and prove outcome on-prem/edge without assembling OnCall + Temporal + IoT RPC.
- **Use neighbors** when you only need paging, generic workflows, or device twins without the full three-never loop.
- **Compose**: Alertmanager/OnCall → webhook → Relay Accept → … → Action Gateway → telemetry probe.

Related: [ARCHITECTURE.md](ARCHITECTURE.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) · [brand/](brand/)
