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
          +----→ Postgres (PVC, migrations 001–010)
          |
          +----→ in-process bus (mock)
          |
          v
   multi-queue worker pools (leased jobs)
     notify | escalate | act/verify | outbox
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

## Multi-tenancy

One process serves many tenants — a tenant registry (add/modify/purge/delete) plus fully isolated per-tenant data *and* live dispatch (action targets, notify channels, verify probe, Forge). See [MULTI_TENANCY.md](MULTI_TENANCY.md).

## Security

Custom JWT auth with per-token revocation (logout invalidates immediately, not at TTL expiry) and per-process rate limiting on login/event-ingestion/tenant-creation. See [SECURITY.md](SECURITY.md).

## Operator console

React Native / Expo command center — [UX.md](UX.md) (Apple Store–inspired light console; Action Blue `#0071e3`, default light theme). Live `/readyz`; SSE `/v1/stream` with poll fallback. The compiled web build is embedded into the Relay binary itself (`backend/internal/webui/`, `go:embed dist/`) and served at `/` — there is no separately hosted frontend to deploy or keep in sync.

## Verification

[VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) · [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) · [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md)

| Layer | Proof |
|-------|--------|
| L5–L7 | smoke / matrix / UX API |
| L8 | SSH memory deploy |
| L9 | k3s Postgres + gateway + Relay E2E |

## Failure domains

API/worker, data-store, event-bus, notification-provider, action/verification. Persist across domain boundaries before relying on the next domain.

## Async & multi-queue (notification volume)

Accept is **synchronous and fast**. Notify / escalate / act / verify are **durable async jobs** in `relay_jobs` (not fire-and-forget goroutines, not inline in the HTTP accept path).

```text
Accept (HTTP) ──► relay_jobs + transactional outbox
                      │
         ┌────────────┼────────────────┐
         ▼            ▼                ▼
   notify pool   escalate pool    act pool
   (notify_initial,  (ack_timeout)  (execute_action,
    publish_event)                   auto_verify,
                                     poll_forge_decision)
         │
         ▼
   outbox pool ──► Bus.Publish (fan-out; not the control-loop notify path)
```

| Concern | Approach |
|---------|----------|
| Async | `ClaimDueJobs` + lease reclaim (`FOR UPDATE SKIP LOCKED` on Postgres) |
| Multi-queue | Separate worker pools claim by job **kind** so slow SMS does not block act/verify |
| Per-channel | One `notify_initial` job per policy channel (payload `channel`) so provider failures isolate |
| Priority | Critical/high severity get earlier `run_at` than bulk advisories |
| Scale-out | Multiple Relay replicas share the same job table via leases |
| Backpressure | Accept still succeeds; pending-by-kind metrics + alerts signal lag |

Config knobs: `RELAY_NOTIFY_WORKERS`, `RELAY_ESCALATE_WORKERS`, `RELAY_ACTION_WORKERS`, `RELAY_OUTBOX_WORKERS`, `RELAY_WORKER_INTERVAL`, `RELAY_JOB_BATCH_SIZE`.

Flood regression: `COUNT=200 BASE=http://HOST:PORT ./scripts/notify-flood.sh`.

Outbox stays bus fan-out only. Control-loop notifications stay on jobs (no required Kafka/Redis).

## Act targets

`RELAY_ACTION_TARGETS` maps logical targets → HTTP Action Gateway URLs (same [contract](ACTION_GATEWAY_CONTRACT.md)):

| Target example | Points at |
|----------------|-----------|
| `farm-controller=mock://…` | PoV mock |
| `farm-controller=http://action-gateway:8090/v1/actions` | Built-in gateway |
| `farm-controller=http://fasaljet-stub:8091/v1/actions` | [examples/fasaljet-adapter](../examples/fasaljet-adapter) |
| `farm-controller=http://thingsboard/api/…` | Customer ThingsBoard/Ditto-style command URL (adapter honors Idempotency-Key) |

Relay never calls device SDKs directly — the gateway/adapter owns side effects.

## Workflow & policy neighbors (positioning)

| Layer | Role | In Relay |
|-------|------|----------|
| **Relay jobs** | Durable Notify→Ack→Act→Verify | Default — do **not** require Temporal |
| **Temporal adapter** | Optional scale-out worker backend | `internal/workflow` façade; local engine default |
| **OPA / Gatekeeper** | Approve/deny only | Optional *around* ack; does not replace notify/act/verify |
| **Forge Decision Records** | Human freeze/attest | `decision_backend=forge` then Action Gateway still acts |
| **Alertmanager / OnCall** | Paging upstream | [examples/alertmanager-webhook](../examples/alertmanager-webhook) → Accept |
| **Nodra (edge runtime)** | Offline MQTT/HTTP + WAL at the site | [NODRA.md](NODRA.md) · `nodra-relay-bridge` → Accept |

Full matrix: [COMPARISON.md](COMPARISON.md).

## Optional cloud adapters

If `GCP_PROJECT_ID` / `FIREBASE_PROJECT_ID` are set, Relay can use Pub/Sub and FCM. They are **not** required for on-prem or edge. Optional air-gap push: `NTFY_URL` enables the `ntfy` notify channel.
