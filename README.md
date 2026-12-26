<p align="center">
  <img src="docs/assets/banner.svg" alt="Zyvor Revati: never lose an accepted event" width="100%">
</p>

<p align="center">
  A reliability control plane for the alerts and actions that must not be dropped.<br>
  Revati tracks each event until someone owns it and the outcome has been checked.
</p>

<p align="center">
  <a href="https://zyvorai.github.io/zyvor-revati/"><b>Website</b></a> ·
  <a href="#quickstart">Quickstart</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="docs/README.md">Documentation</a> ·
  <a href="LICENSE">Zyvor Production Licence v2.0</a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="site/assets/console-dark.webp">
    <img src="site/assets/console-light.webp" alt="The Revati console listing events that are awaiting acknowledgement, notifying, acknowledged and verified" width="90%">
  </picture>
</p>

## Why

Sent is not the same as done. A message can be delivered and still be ignored. A command can return success and still change nothing. Revati keeps the loop open past both.

| | What Revati does |
|---|---|
| **Durable** | Stores the event, its first job and an audit entry before it answers. Use PostgreSQL to keep them across restarts. |
| **Acknowledged** | Follows the policy's escalation steps when nobody answers in time. |
| **Idempotent** | Returns the original event for a repeated idempotency key, and sends a key with every action. |
| **Verified** | Where a policy asks for verification, does not call an action successful until the probes agree. |

Revati does not claim exactly-once delivery to people or radios.

## What it is for

Revati is a server you run. Your systems send it events; it pages people, waits for a decision, runs the approved action and checks that it worked.

| Use case | Try it |
|---|---|
| Pumps and irrigation: approve, run once, check the effect | [`01-pump.sh`](examples/use-cases/01-pump.sh) |
| Remote sites with poor links | [`02-offline-site.sh`](examples/use-cases/02-offline-site.sh) |
| Alertmanager or Grafana alerts that must be owned | [`03-alertmanager.sh`](examples/use-cases/03-alertmanager.sh) |
| AI agents that may propose but never approve | [`04-ai-agent.sh`](examples/use-cases/04-ai-agent.sh) |
| Moving off AWS IoT Events | [`05-aws-iot-events.sh`](examples/use-cases/05-aws-iot-events.sh) |

With the quickstart running, `./examples/use-cases/run-all.sh` runs them all.

**Look elsewhere** if you only need to send notifications, want a hosted paging service with phone calls built in, or want general workflow code.

## Quickstart

You need Git, Go 1.27, Node.js and `curl`. This starts a throwaway instance: demo sign-in is on and everything is held in memory.

```bash
git clone https://github.com/zyvorai/zyvor-revati
cd zyvor-revati

# Build the web console into the binary (skip this to run the API only)
(cd frontend && npm ci)
./scripts/build-webui.sh

# Start Revati. The tenant name is required.
cd backend
REVATI_TENANT=demo go run ./cmd/revati
```

Open <http://localhost:8080> and sign in with `demo` / `demo`. To drive it from a second terminal, send a critical event that asks for an action:

```bash
TOKEN=$(curl -s localhost:8080/v1/auth/login -d '{"username":"demo","password":"demo"}' \
  | python3 -c 'import json,sys;print(json.load(sys.stdin)["token"])')

curl -s localhost:8080/v1/events -H "Authorization: Bearer $TOKEN" -d '{
  "type": "irrigation.required", "severity": "critical",
  "source": "Pump Room 1", "idempotency_key": "pump-1-run-42",
  "data": {"recommended_action": {"target": "farm-controller", "command": "irrigation.start"}}
}'
```

Then approve it, using the `event.id` from the reply:

```bash
curl -s -X POST localhost:8080/v1/events/EVENT_ID/ack \
  -H "Authorization: Bearer $TOKEN" -d '{"decision":"approve"}'

curl -s localhost:8080/v1/events/EVENT_ID -H "Authorization: Bearer $TOKEN"
```

Within a few seconds the event reads `verified`. In this demo setup the action and its verification are simulated. Sending the same event again returns `"duplicate": true` and does nothing twice.

## Architecture

```mermaid
flowchart LR
  subgraph sources [Sources]
    A[Your systems and SDKs]
    B[Alertmanager and Grafana]
    C[revati-agent offline spool]
  end
  subgraph core [Revati]
    API[HTTP API and console]
    DB[(Store: memory or PostgreSQL)]
    W[Worker pools: notify, escalate, act, outbox]
  end
  A --> API
  B --> API
  C --> API
  API -->|event, job, audit| DB
  DB -->|leased jobs| W
  W --> N[Notification channels]
  N --> P((People))
  P -->|acknowledge, approve, reject| API
  W -->|action with idempotency key| G[Action target or Action Gateway]
  G --> H[Your adapter and equipment]
  W -->|verification probes| T[Telemetry]
```

Accepting an event is synchronous. Everything after it is a durable job that is retried with backoff and ends in a dead-letter queue if it keeps failing. The bundled Action Gateway records idempotency keys; reaching real equipment takes an adapter that follows the [same contract](docs/ACTION_GATEWAY_CONTRACT.md). More detail in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Features

- **Channels:** push, SMS, email, WhatsApp, Slack, Teams, ntfy and [signed webhooks](docs/WEBHOOKS.md). Demo mode uses mocks.
- **[On call](docs/ONCALL.md):** contacts, teams, rotations and overrides.
- **[Noise control](docs/NOISE_CONTROL.md):** silences, maintenance windows, grouping and inhibition.
- **[Approvals](docs/APPROVALS.md):** one approver, two different approvers, or automatic for low-risk events.
- **[Verification](docs/VERIFICATION.md) and [rollback](docs/ROLLBACK.md):** several probes with a quorum, and a compensating action when the check fails.
- **[Reply to acknowledge](docs/REPLY_TO_ACK.md):** from a notification link or SMS. These cannot approve an action.
- **[Alert receivers](docs/ALERT_RECEIVERS.md):** Alertmanager and Grafana.
- **[Multi-tenancy](docs/MULTI_TENANCY.md) and [security](docs/SECURITY.md):** isolated tenants, OIDC sign-in, roles, revocable tokens, rate limits, native TLS.
- **[Clients](docs/SDKS.md):** Go, TypeScript and Python, plus the `revatictl` command line.
- **[Offline edge spool](docs/EDGE_OFFLINE.md):** `revati-agent` keeps events on disk while the server is unreachable.
- **[AI agents](docs/AGENTS.md):** over MCP, agents can propose and never approve.

## Running it for real

The quickstart is not a production setup. For that you need PostgreSQL (build with `-tags postgres`), demo sign-in off, your own signing secret and an identity provider. The [deployment guide](docs/DEPLOYMENT.md) covers a single VM, Docker Compose, Kubernetes and the Helm chart, and `scripts/check-prod-config.sh` rejects unsafe production settings.

## Develop

```bash
cd backend && go test ./...      # server
cd frontend && npm test          # console
make e2e-ui                      # console in a real browser
make site-test && make site      # website
```

## Licence

[Zyvor Production Licence v2.0](LICENSE). Copyright 2026 Zyvor AI Labs Private Limited. Production use needs a paid order. Releases published earlier under Apache-2.0 keep that licence. Commercial support is described in [docs/SUBSCRIPTION-MODEL.md](docs/SUBSCRIPTION-MODEL.md).
