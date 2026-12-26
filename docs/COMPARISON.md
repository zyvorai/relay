# Zyvor Revati vs open-source neighbors

**Product:** Zyvor Revati · **Repo:** [zyvorai/zyvor-revati](https://github.com/zyvorai/zyvor-revati)

Revati is an **edge reliability control plane**: Accept → Notify → Ack → Act → Verify, with three product laws — never lose an accepted event; never knowingly double-execute a critical action; never mark `verified` without evidence.

Neighbors cover **slices**. None we know of fills Revati's whole loop, in particular the last step: checking that the real-world effect happened. This page says where each neighbor stops and what Revati does about it. It also says where Revati does **not** compete.

**How to read the status columns.** *Shipped* means it is in the repository, covered by tests, and exercised by a script in CI. *Planned* means not built. Statements about other products are taken from their own documentation or from the sources linked below; vendor-written sources are marked, and a claim we could not confirm is left out rather than softened. Check a vendor's current docs before relying on a row. Last reviewed 26 December 2026; rows not marked with a 2026 source were carried over from the earlier review.

```text
PagerDuty / incident.io / Rootly     →  page, coordinate and resolve people (cloud)
GoAlert / Alertmanager / Keep / ntfy →  notify + ack only
Svix / Hookdeck / Convoy             →  deliver webhooks reliably
Temporal / Inngest / Restate         →  durable code (build the loop yourself)
AWS IoT Events / ThingsBoard / Node-RED → device logic without the three nevers
NATS / Kafka / Debezium              →  transport / CDC only
OPA / Forge DR                       →  approve / freeze only
                    ↓
              Zyvor Revati loop
```

## Where Revati is different

1. **It checks the effect.** After an approved action runs, Revati probes telemetry and records evidence (several probes with a quorum, and a time the reading must hold). It does not mark an event `verified` without it. If an executed action fails verification, a declared rollback runs automatically, with its own idempotency key.
2. **It will not double-execute.** Actions go through a gateway contract with an `Idempotency-Key`; the dry-run shows what would be touched and whether rollback exists before anyone approves.
3. **It runs on your edge.** One binary with the console embedded, a Postgres or in-memory store, and an edge spool that keeps accepting events while the central Revati is down and forwards them later with the same keys, so a replay cannot duplicate.
4. **It treats agents as untrusted.** An `agent` role can propose but never approve or run; the MCP server has no approve or execute tool; event text is labelled as untrusted data.

## What Revati ships against the 2026 table-stakes list

| Capability | Status | Where |
|------------|--------|-------|
| Service accounts / API keys (hashed, scoped, revocable) | Shipped | [AGENTS.md](AGENTS.md), Settings |
| Schedules, rotations, overrides, teams, escalation to whoever is on call | Shipped | [ONCALL.md](ONCALL.md) |
| Silences, maintenance windows, grouping of repeats, inhibition | Shipped | [NOISE_CONTROL.md](NOISE_CONTROL.md) |
| Acknowledge from a notification link or SMS reply (acknowledge only) | Shipped | [REPLY_TO_ACK.md](REPLY_TO_ACK.md) |
| Signed outbound webhooks (Standard Webhooks), retries, DLQ, replay | Shipped | [WEBHOOKS.md](WEBHOOKS.md), [REPLAY.md](REPLAY.md) |
| Native Alertmanager and Grafana receivers | Shipped | [ALERT_RECEIVERS.md](ALERT_RECEIVERS.md) |
| Go, TypeScript and Python clients; `revatictl` | Shipped (in the repo; not published to package registries) | [SDKS.md](SDKS.md) |
| W3C `traceparent` propagation; MTTA, MTTR and rate insights | Shipped | [INSIGHTS_AND_TRACING.md](INSIGHTS_AND_TRACING.md) |
| MCP server for agents | Shipped (stdio only) | [AGENTS.md](AGENTS.md) |
| AWS IoT Events importer | Shipped (translates a documented subset) | [AWS_IOT_EVENTS_MIGRATION.md](AWS_IOT_EVENTS_MIGRATION.md) |
| OTLP export of traces and metrics | **Planned** (propagation only today) | |
| AI triage / summarisation of incidents | **Planned**, not started | |
| Per-contact quiet hours; iCal feed of a schedule | Shipped (API; not in the console yet) | [ONCALL.md](ONCALL.md) |
| PagerDuty import | **Planned** | |
| Multi-layer schedule builder in the console | **Planned** (the API accepts layers; the console builds one) | |
| Policy matching by prefix (`pump.*`) | Shipped | [README.md](README.md) |
| Sampled review of auto-approved actions | Shipped (API; not in the console yet) | [APPROVALS.md](APPROVALS.md) |

## Commercial incident and on-call products

| Product | What it is built for | Where it stops, relative to Revati | Revati's position |
|---------|---------------------|-----------------------------------|------------------|
| [PagerDuty](https://www.pagerduty.com/) | Paging, schedules, alert grouping, and Paige, an SRE agent announced on 3 November 2026 that can act with or without a person approving ([PagerDuty announcement](https://www.pagerduty.com/newsroom/pagerduty-2026-fall-launch/)) | Cloud service. The sources we read describe approval of remediation, not checking afterwards that it worked or rolling it back | Revati has no AI responder. It adds approval-gated action and verified outcome, and runs on your hardware |
| [incident.io](https://incident.io/) and [Rootly](https://rootly.com/) | Slack-native incident response, AI-assisted (vendor-written comparisons) | Same shape: coordinating people in chat | Revati has no Slack-native incident workflow; its Slack support is notification with a link button |
| [GoAlert](https://github.com/target/goalert) | Self-hosted on-call; open source | Needs your own SMS/voice provider; no runbook execution or verification (per a third-party comparison) | Revati has comparable schedules and escalation, and adds the Act and Verify steps |
| Grafana OnCall OSS | Self-hosted on-call | Archived on 24 March 2026; its cloud-based push, SMS and phone notifications ended that day ([Grafana docs](https://grafana.com/docs/oncall/latest/set-up/open-source/)) | If you ran it, Revati is a self-hosted option, though there is no importer for its data |
| Opsgenie | Atlassian paging product | New sales ended on 4 June 2025 and access ends on 5 April 2027 ([Atlassian](https://www.atlassian.com/software/opsgenie/migration)) | If you are moving, note that Revati has no Opsgenie importer |

Revati does **not** match these products on: phone-call paging out of the box (SMS and voice need your own provider), mobile apps with rich push, status pages, post-incident reviews, SSO breadth, or integrations catalogue size.

## Webhook delivery platforms

| Product | Strength | Gap relative to Revati | Revati's position |
|---------|----------|-----------------------|------------------|
| [Svix](https://www.svix.com/), [Hookdeck](https://hookdeck.com/), [Convoy](https://github.com/frain-dev/convoy) | Signing, retries, logs, replay, SDKs, portals for your customers (vendor-written overview) | Aimed at delivering webhooks, not at approval or verification | Revati signs outbound webhooks to the Standard Webhooks scheme and retries through the same jobs and DLQ, but has no customer-facing portal and no hosted edge. Use Svix or Hookdeck if delivery to many third parties is your problem |

## Durable-execution frameworks

| Product | Strength | Gap relative to Revati | Revati's position |
|---------|----------|-----------------------|------------------|
| [Temporal](https://temporal.io/), [Inngest](https://www.inngest.com/), [Restate](https://restate.dev/) | Durable code, including waiting for a person's approval ([Temporal](https://docs.temporal.io/ai-cookbook/human-in-the-loop-python), [Restate](https://docs.restate.dev/ai/patterns/human-in-the-loop)) | A framework you program; notification, escalation and proof of effect are yours to build | Revati is the packaged loop with a console. If you need arbitrary workflows, use one of these; Revati does not run user code |

## AWS IoT Events

AWS ended support for AWS IoT Events on 20 May 2026 and stopped taking new customers on 20 May 2025 ([AWS notice](https://docs.aws.amazon.com/iotevents/latest/developerguide/iotevents-end-of-support.html)). `revatictl import aws-iot-events` turns a detector model into Revati policies. It does not evaluate conditions (your sender now owns them), and it has no variables or timers, data sinks, or per-device state; each is listed in the import report and in [AWS_IOT_EVENTS_MIGRATION.md](AWS_IOT_EVENTS_MIGRATION.md). Treat the output as a starting point to review, not a finished migration.

## Agent approval gates

Practitioner guidance on approving agent actions agrees on a few points: gate before the side effect, make the action idempotent, show the impact, and avoid rubber-stamping (these are blog posts, not standards). Revati's version: an agent key can only propose; approval tiers (`auto`, `single`, `dual`) per policy; a dry-run preview of affected targets and whether rollback exists. A share of automatic approvals can be queued for a person to review ([APPROVALS.md](APPROVALS.md)). Revati does not rate the risk of an agent's request for you; the tier is whatever the policy says.

## Open-source neighbors


### On-call / notify / ack

| Neighbor | Gap they leave | Revati fills with | Status |
|----------|----------------|------------------|--------|
| [Grafana OnCall](https://github.com/grafana/oncall) (archived) | No Act→Verify / controller idempotency | Action Gateway + Idempotency-Key + verify probe | Shipped |
| [Alertmanager](https://github.com/prometheus/alertmanager) | No approve→physical act→telemetry verify | Ack + Act + `verification_probe`; **Alertmanager → Accept webhook** | Shipped + [examples/alertmanager-webhook](../examples/alertmanager-webhook) |
| [Keep](https://github.com/keephq/keep) | Alert correlation and workflows; [Elastic announced it would acquire Keep](https://www.elastic.co/blog/elastic-and-keep-join-forces) and keep it open source. Not an edge Action Gateway loop | Edge deploy + [fasaljet-adapter](../examples/fasaljet-adapter); Keep = upstream only | Shipped |
| [ntfy](https://github.com/binwiederhier/ntfy) / [Apprise](https://github.com/caronc/apprise) | Delivery only | Multi-channel notify + escalate + multi-queue; optional **ntfy provider** (`NTFY_URL`) | Shipped |

### Durable workflow

| Neighbor | Gap they leave | Revati fills with | Status |
|----------|----------------|------------------|--------|
| [Temporal](https://github.com/temporalio/temporal) | Build Notify/Act/Verify yourself | Packaged job kinds, leases, DLQ, backoff — **Revati jobs are the loop** | Shipped (Temporal adapter optional, not required) |
| [Cadence](https://github.com/cadence-workflow/cadence) | Same | Same | Shipped |
| [Conductor](https://github.com/conductor-oss/conductor) / Orkes | Generic BPM | Farm-shaped policies + Fasal scenarios | Shipped (no Conductor port) |
| [Argo Workflows](https://github.com/argoproj/argo-workflows) | Batch DAGs | Operator ack→controller, not CI jobs | Explicit non-goal |

### Events / outbox / messaging

| Neighbor | Gap they leave | Revati fills with | Status |
|----------|----------------|------------------|--------|
| [NATS JetStream](https://github.com/nats-io/nats-server) | Transport only | Outbox + inbox + control-loop jobs (mock bus default) | Shipped |
| [Kafka](https://github.com/apache/kafka) + outbox libs | Infra, not Ack→Act→Verify | Same + optional GCP Pub/Sub | Shipped |
| [Debezium](https://github.com/debezium/debezium) | CDC ≠ ops plane | Accept is ops ingress | Do not adopt as core |

### IoT / edge actuation

| Neighbor | Gap they leave | Revati fills with | Status |
|----------|----------------|------------------|--------|
| [ThingsBoard](https://github.com/thingsboard/thingsboard) | Soft three-nevers | Product laws + verify gate; prod **requires** `REVATI_VERIFY_PROBE_URL` | Shipped |
| [Eclipse Ditto](https://github.com/eclipse-ditto/ditto) | Twin API ≠ ops loop | Revati = ops; Ditto/ThingsBoard URL can be an Act target | Doc + contract |
| [Node-RED](https://github.com/node-red/node-red) | Fragile leased jobs / DLQ | Leased jobs, DLQ, Action Gateway | Shipped |
| [Home Assistant](https://github.com/home-assistant/core) | Consumer home | Multi-tenant farm reliability | Explicit non-goal |

### Policy / human gate

| Neighbor | Gap they leave | Revati fills with | Status |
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
| “Success” without telemetry | `REVATI_VERIFY_PROBE_URL` / `data.verification_probe` (demo delay = PoV only) |
| Paging tools don’t feed Revati | [examples/alertmanager-webhook](../examples/alertmanager-webhook) |
| Ops blind after PoV | Prometheus rules + `revati_jobs_pending` |
| Staging controller | [examples/fasaljet-adapter](../examples/fasaljet-adapter) |

## Still open (not claimed)

See also the **Planned** rows above.

| Gap | Why open |
|-----|----------|
| Live FasalJet credentials | Customer-owned; adapter `FASALJET_MODE=live` |
| HA Postgres / Patroni | Optional [k8s/ha/](../k8s/ha/); default edge = single PVC |
| Per-process rate limiting is not shared across replicas | Fix before advertising multi-replica HA |
| Contractual 99.99% SLO | Explicitly out — ops targets only: [OPERATIONAL_SLO.md](OPERATIONAL_SLO.md) |
| Chaos E8–E10 multi-node k3s | Follow-up |

OIDC browser redirect (Expo web) — PKCE + `/v1/auth/oidc/callback` when `REVATI_OIDC_REDIRECT_URI` is set (native still uses paste-token) — **shipped**, not open.

## When to use Revati vs glue

- **Use Revati** when operators must approve physical farm/site actions and prove outcome on-prem/edge without assembling OnCall + Temporal + IoT RPC.
- **Use neighbors** when you only need paging, generic workflows, or device twins without the full three-never loop.
- **Compose**: Alertmanager/OnCall → webhook → Revati Accept → … → Action Gateway → telemetry probe.

Related: [ARCHITECTURE.md](ARCHITECTURE.md) · [brand/](brand/)
