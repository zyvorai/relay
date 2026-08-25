# FasalJet Action Gateway adapter (stub)

Staging stub that honors the Relay **Action Gateway contract**. Point Relay at it without live FasalJet credentials:

```bash
# Terminal A — stub
cd examples/fasaljet-adapter && go run .

# Terminal B — Relay
export RELAY_ACTION_TARGETS=farm-controller=http://127.0.0.1:8091/v1/actions
# optional verify against stub telemetry:
export RELAY_VERIFY_PROBE_URL=http://127.0.0.1:8091/v1/telemetry/A4
```

Customer Week-2: replace this process with a real adapter that calls FasalJet APIs while keeping the same HTTP surface.

## Contract (Relay → adapter)

| Item | Requirement |
|------|-------------|
| Method / path | `POST /v1/actions` |
| Header | `Idempotency-Key` **required** — same key must not re-execute |
| Body JSON | `action_id`, `event_id`, `command`, `payload` |
| Success | HTTP 2xx JSON: `provider_id`, `state` (`executed`), optional `evidence` |
| Replay | Return stored result; optional `X-Idempotent-Replay: true` |

Full contract: [docs/ACTION_GATEWAY_CONTRACT.md](../../docs/ACTION_GATEWAY_CONTRACT.md).

## Stub endpoints

| Path | Purpose |
|------|---------|
| `POST /v1/actions` | Accept command; persist by Idempotency-Key |
| `GET /v1/commands` | List recorded commands (debug) |
| `GET /v1/telemetry/{zone}` | Fake zone state for verification probes |
| `GET /healthz` | Liveness |

## Tests

```bash
cd examples/fasaljet-adapter && go test ./...
```
