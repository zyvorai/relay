# AgentOps — Generic Agentic Alert & Operations Manager (Go)

> Lives in the Zyvor Revati monorepo as [`agentops/`](.) (`github.com/zyvorai/zyvor-revati/agentops`). Prototype / v0.1 — do not expose external action tools on untrusted networks without `API_TOKEN` and further RBAC.

AgentOps is a Kubernetes-native Go service that turns heterogeneous events into correlated incidents and optionally uses an LLM to reason, delegate investigations, recommend actions, call tools, request approvals, and verify outcomes.

It is intentionally **domain-neutral**. Agriculture, Kubernetes/SRE, facilities, industrial IoT, retail, security operations, customer support, and other teams reuse the same core by changing domain packs, skills and connectors.

## Hermes-inspired design

The design borrows reusable architectural ideas from Hermes Agent rather than copying its Python implementation:

- an iterative model → tool → result agent loop;
- a central registry and toolsets;
- isolated delegated child agents with narrower capabilities;
- on-demand skills;
- persistent operational memory;
- explicit approval gates before side effects;
- external integrations as dynamically registered tools.

## Flow

```text
Events / Webhooks / Telemetry
          |
          v
+--------------------+
| Correlation Engine | <-- domain-packs/*.json
+---------+----------+
          |
          v
+--------------------+     +------------------+
| Incident Store     |<--->| Supervisor Agent |
+--------------------+     +--------+---------+
                                    |
             +----------------------+------------------+
             |                      |                  |
         Tool Registry          Skills            Delegates
             |                                         |
     +-------+---------+                         read-only child
     |                 |                            agents
 internal writes   external actions
                       |
                 Approval Gate
                       |
                 connectors/webhooks
```

## Run locally without an LLM

Deterministic event correlation works with no model/API key:

```bash
mkdir -p data
STATE_PATH=./data/state.json \
DOMAIN_PACK=./domain-packs/generic.json \
SKILLS_DIR=./skills \
CONNECTORS_PATH=./configs/connectors.json \
SCHEDULES_PATH=./configs/schedules.json \
go run ./cmd/agentops
```

Then:

```bash
./scripts/demo.sh
```

## Enable an OpenAI-compatible model

Works with OpenAI-compatible endpoints such as vLLM, llama.cpp server, many gateways, or other compatible providers:

```bash
export LLM_BASE_URL=http://localhost:8000
export LLM_MODEL=your-model
export LLM_API_KEY='optional-key'
export AUTONOMY_LEVEL=1
make run
```

The client calls `POST $LLM_BASE_URL/v1/chat/completions` and uses standard function/tool calling.

## API

When `API_TOKEN` is set, all `/v1/*` routes require `Authorization: Bearer <token>`. `/healthz` and `/readyz` stay open. Leave `API_TOKEN` unset only for local demos.

- `POST /v1/events` — ingest a generic event and correlate incidents
- `GET /v1/events`
- `GET /v1/incidents`
- `GET /v1/incidents/{id}`
- `POST /v1/agent/run` — run the supervisor agent
- `GET /v1/approvals`
- `POST /v1/approvals/{id}/approve` — approve and immediately execute the stored tool call
- `POST /v1/approvals/{id}/reject`
- `GET /healthz`, `GET /readyz`

Approvals follow a strict state machine (`pending → approved|rejected → executing → executed|failed`). Terminal states cannot be replayed.

Generic event schema:

```json
{
  "source": "prometheus|iot|app|farm|bms|custom",
  "type": "domain.event_type",
  "severity": "critical|high|medium|warning|low|info",
  "subject": "resource-or-business-object",
  "message": "human readable event",
  "labels": {"site":"...", "cluster":"...", "farm":"..."},
  "metrics": {"temperature_c": 12.4},
  "payload": {}
}
```

## Domain packs

`DOMAIN_PACK` selects correlation rules. Examples ship for:

- `domain-packs/generic.json`
- `domain-packs/agriculture.json`
- `domain-packs/kubernetes.json`
- `domain-packs/facilities.json`

A customer can create a new pack without changing Go code.

## Skills

Markdown files in `skills/` are procedural memory. The model only sees a catalog initially and can call `skill_load` to fetch the full procedure when needed. This keeps the system prompt small.

## Scheduled agent runs

`configs/schedules.json` defines recurring agent jobs. Jobs run in fresh prompts on a fixed interval and use the same tool policy/approval gate as interactive runs. Intervals below 60 seconds are ignored to prevent accidental hot loops.

See `configs/schedules.example.json`.

## External connectors

`configs/connectors.json` dynamically registers organization-specific HTTP actions as tools. `configs/connectors.example.json` shows a ticketing connector.

**Security:** every connector hostname must appear in `ALLOWED_WEBHOOK_HOSTS`; an empty allowlist denies all outbound webhook tools. Outbound HTTP clients re-check the allowlist on every redirect hop and refuse connections to loopback/private/link-local/metadata addresses.

## Autonomy levels

- `L0` / `L1`: read/recommend; state-changing or external actions require approval.
- `L2`: internal state writes can proceed; external actions require approval.
- `L3`: still approval-gated for any `external` risk class (guarded ≠ automatic). Prefer per-tool policy before raising autonomy.
- `L4`: automatic external actions; destructive-class tools still always require explicit approval.

Keep high-impact domain actions (chemical dosing, production shutdown, financial transfers, destructive infrastructure operations, etc.) behind dedicated validated tools and explicit policy, not a generic webhook.

## Delegation

The supervisor exposes `delegate_task`. Child agents:

- start with fresh context;
- inherit no hidden parent conversation;
- receive only the explicit goal/context;
- cannot use `actions`, `connectors`, or memory writes;
- cannot recursively delegate in this starter;
- are concurrency-limited by `MAX_DELEGATE_CHILDREN`.

This is deliberately capability-monotonic: a child cannot grant itself permissions the parent did not have.

## Kubernetes

Build/push the image, update `k8s/deployment.yaml`, then:

```bash
kubectl apply -f k8s/pvc.yaml
kubectl apply -f k8s/secret.example.yaml   # replace example values first
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
```

For an in-cluster private model, point `base-url` to the vLLM/llama.cpp/OpenAI-compatible Service DNS name.

The starter uses a single-writer JSON state snapshot on a PVC. It deliberately deploys one replica. For HA production use, replace `internal/state` with PostgreSQL/CockroachDB and add a queue (NATS/Kafka/JetStream) for ingestion/work dispatch.

## Production extensions

Recommended next layers:

1. PostgreSQL state + immutable audit log.
2. NATS JetStream or Kafka event bus.
3. OIDC/RBAC and tenant isolation.
4. OpenTelemetry traces/metrics.
5. Native MCP client/server bridge for tool ecosystems.
6. Signed connector manifests and per-tool secrets.
7. Policy engine adapter (OPA/Cedar) for organization-specific action rules.
8. Pluggable memory/vector search.
9. Cron/condition jobs persisted in the DB.
10. Verification workflows: an action is not successful until its declared health signal is observed.
