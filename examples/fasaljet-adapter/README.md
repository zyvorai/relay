# FasalJet Action Gateway adapter

Honors the Relay **Action Gateway contract**. Two modes:

| Mode | Env | Use |
|------|-----|-----|
| `stub` (default) | — | PoV / staging without credentials |
| `live` | `FASALJET_API_BASE_URL` + `FASALJET_API_KEY` | Customer Week-2 — [FASALJET_WEEK2.md](../../docs/FASALJET_WEEK2.md) |

```bash
# Stub
cd examples/fasaljet-adapter && go run .

# Live
FASALJET_MODE=live FASALJET_API_BASE_URL=https://api.example FASALJET_API_KEY=… go run .

export RELAY_ACTION_TARGETS=farm-controller=http://127.0.0.1:8091/v1/actions
export RELAY_VERIFY_PROBE_URL=http://127.0.0.1:8091/v1/telemetry/A4
```

## Contract

| Item | Requirement |
|------|-------------|
| Method / path | `POST /v1/actions` |
| Header | `Idempotency-Key` **required** |
| Body | `action_id`, `event_id`, `command`, `payload` |
| Success | HTTP 2xx: `provider_id`, `state=executed` |

Full contract: [docs/ACTION_GATEWAY_CONTRACT.md](../../docs/ACTION_GATEWAY_CONTRACT.md).

## Tests

```bash
cd examples/fasaljet-adapter && go test ./...
```
