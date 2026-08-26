# Fasal Pub/Sub gateway

An on-prem Google Pub/Sub-protocol-compatible gateway in front of Relay, for
Fasal deployments with no real Google Cloud project involved. Fasal's own
Pub/Sub-based tooling talks to this gateway exactly as it would talk to real
`pubsub.googleapis.com`; the gateway translates both directions onto Relay's
real API. Full contract and rationale: [docs/FASAL_PUBSUB_GATEWAY.md](../../docs/FASAL_PUBSUB_GATEWAY.md).

```bash
cd examples/fasal-pubsub-gateway
RELAY_BASE_URL=http://127.0.0.1:8080 RELAY_AUTH_TOKEN=demo-token go run .

export RELAY_ACTION_TARGETS=farm-controller=http://127.0.0.1:7080/v1/actions
```

## Two directions, one binary

| Direction | How | Relay call |
|-----------|-----|------------|
| Fasal publishes -> Relay events | gRPC `Publisher.Publish` (`:7051`) or REST `POST /v1/projects/{project}/topics/{topic}:publish` (`:7080`) | `POST {RELAY_BASE_URL}/v1/events` |
| Relay actions -> Fasal pulls | Relay's Action Gateway contract: `POST /v1/actions` (`:7080`) | enqueued onto a Pub/Sub subscription; Fasal's consumer calls `Subscriber.Pull`/`StreamingPull`/`Acknowledge` |

**Wire contract:** the topic name a message is published to *is* the Relay
event type (e.g. `irrigation.required`). Message attributes/data map 1:1 onto
[docs/FASAL_ACCOMMODATION.md](../../docs/FASAL_ACCOMMODATION.md) #5 Step A's
event schema — `severity`/`source`/`idempotency_key` as attributes, JSON body
as `data`.

## Env

| Var | Default | Notes |
|-----|---------|-------|
| `RELAY_BASE_URL` | `http://127.0.0.1:8080` | Relay's REST API |
| `RELAY_AUTH_TOKEN` | `demo-token` | Sent as `?token=demo-token` (Relay demo mode) or `Authorization: Bearer` otherwise |
| `FASAL_GCP_PROJECT` | `fasal-onprem` | Project segment in Pub/Sub resource names |
| `FASAL_ACTIONS_TOPIC` / `FASAL_ACTIONS_SUBSCRIPTION` | `farm-actions` / `farm-actions-sub` | Outbound action queue |
| `GATEWAY_GRPC_ADDR` | `:7051` | Pub/Sub gRPC surface |
| `GATEWAY_HTTP_ADDR` | `:7080` | Action Gateway + REST publish + `/healthz` |
| `GATEWAY_AUTH_TOKEN` | unset (open) | Shared secret required on both surfaces when set; see Auth below |

## Auth

Set `GATEWAY_AUTH_TOKEN` to require a shared secret. `/healthz` always stays open. Everything else needs either `Authorization: Bearer <token>` or, on `POST /v1/actions` only, HTTP Basic auth with the token as the password — Relay's own Action Gateway caller can't send a Bearer header (no config for one), but `net/http` sends Basic auth automatically for userinfo in a URL:

```bash
RELAY_ACTION_TARGETS=farm-controller=http://gateway:<GATEWAY_AUTH_TOKEN>@127.0.0.1:7080/v1/actions
```

## Tests

```bash
cd examples/fasal-pubsub-gateway && go test ./...
```
