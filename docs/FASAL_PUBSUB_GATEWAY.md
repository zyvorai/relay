# Fasal Pub/Sub gateway (on-prem)

**Customer context:** [fasal.co](https://fasal.co/) tooling is built against Google Pub/Sub semantics (topics/subscriptions/publish/pull/ack), but the deployment is **on-prem/edge — no real Google Cloud project involved** (see [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md), "Edge / low-connectivity farms — no public-cloud control plane required"). This gateway gives Fasal's Pub/Sub client code a local endpoint that speaks the real protocol, translating both directions onto Relay's actual API.

**Production OSS gateway:** [github.com/zyvorai/relay-pubsub](https://github.com/zyvorai/relay-pubsub) (Rust) — full Google Pub/Sub gRPC/REST compatibility, `relay-events` backend, DLQ/seek/StreamingPull, Helm/systemd/k3s deploy, and CI. Same wire contract as the in-repo Go reference below.

Stub/reference implementation (Go, minimal surface): [examples/fasal-pubsub-gateway](../examples/fasal-pubsub-gateway).

## Why not a real GCP Pub/Sub topic?

Relay already supports real GCP Pub/Sub (`backend/internal/bus/bus.go`'s `GCPPubSub` outbound publisher, `POST /v1/gcp/pubsub/push` inbound receiver) — but that path assumes an actual Google Cloud project sits in the middle. On-prem/edge sites have no such thing, so this gateway implements the Pub/Sub gRPC/REST protocol itself (`cloud.google.com/go/pubsub/v2/apiv1/pubsubpb`'s generated `PublisherServer`/`SubscriberServer` interfaces), backed by Relay's real API instead of Google's.

## Wire contract

Relay's own API has no topics/subscriptions — it's event-lifecycle-shaped (`POST /v1/events`, the Action Gateway contract). So this gateway defines the Pub/Sub-facing contract itself, rather than reverse-engineering Fasal's internal message schema:

- **Topic name is the Relay event type.** Publish to a topic literally named `irrigation.required`, `disease.risk.critical`, etc. — the fixed catalog from [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) §4.1/§4.2.
- **Message attributes/data map onto [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) §5 Step A's event schema:** attribute `severity` -> event severity, attribute `source` -> event source, attribute `idempotency_key` -> event idempotency key (falls back to a hash of the message content, not the Pub/Sub message ID, so a retried publish of the same logical message still dedupes at Relay), message `data` (JSON) -> event `data`.

## Inbound: Fasal publishes -> Relay events

Publish via gRPC (`Publisher.Publish`, port `:7051` by default) or REST (`POST /v1/projects/{project}/topics/{topic}:publish`, port `:7080`) — standard Pub/Sub client libraries work against either without code changes beyond pointing at this gateway's address instead of `pubsub.googleapis.com`. Each publish becomes `POST {RELAY_BASE_URL}/v1/events`.

Subscribing supports both `Subscriber.Pull` and `Subscriber.StreamingPull` — real Pub/Sub client libraries default to `StreamingPull`, so this matters for actually being a drop-in rather than requiring Fasal's consumer to be specially configured for unary pull.

## Outbound: Relay actions -> Fasal pulls

The same binary implements the [Action Gateway contract](ACTION_GATEWAY_CONTRACT.md) (`POST /v1/actions` + `Idempotency-Key`). Point Relay at it:

```bash
RELAY_ACTION_TARGETS=farm-controller=http://<gateway-host>:7080/v1/actions
```

Each action is durably enqueued onto a Pub/Sub subscription (`farm-actions-sub` by default) and the gateway returns 2xx immediately — matching the Action Gateway contract's own model that a 2xx means "durably accepted," not "physically executed." Fasal's on-prem consumer (FasalJet or otherwise) pulls and acks it with the standard Pub/Sub client library. **Verification is unaffected** — it stays Relay's existing telemetry-probe step (`RELAY_VERIFY_PROBE_URL` / `data.verification_probe`), independent of this gateway.

## Auth

Set `GATEWAY_AUTH_TOKEN` to require a shared secret on both surfaces (unset = open, with a startup warning). gRPC and the REST publish route check `Authorization: Bearer <token>`. `POST /v1/actions` also accepts HTTP Basic auth with the token as the password (any username) — this is not optional: Relay's own Action Gateway caller (`backend/internal/action`'s `HTTPExecutor`) sends no `Authorization` header and has no config to add one, but `net/http` sends Basic auth automatically for userinfo embedded in a target URL, so this is the only way Relay itself can authenticate to this endpoint:

```bash
RELAY_ACTION_TARGETS=farm-controller=http://gateway:<GATEWAY_AUTH_TOKEN>@<gateway-host>:7080/v1/actions
```

Fasal's Pub/Sub client (gRPC surface) needs its own way to attach a Bearer token — how depends on how their client is configured (e.g. `PUBSUB_EMULATOR_HOST`-style unauthenticated redirection sends nothing at all; a custom `TokenSource`/`PerRPCCredentials` can send one). That's a Fasal-side integration detail, not something this gateway can guarantee — leave `GATEWAY_AUTH_TOKEN` unset and rely on network-level trust if their client can't be configured to send one.

## Open item

The exact schema Fasal's *own* publishing code produces is not yet confirmed against this contract — the mapping in `examples/fasal-pubsub-gateway/gateway.go`'s `eventFromMessage` is intentionally isolated to one function so it's a one-place edit once that's confirmed with Fasal.

## Rollout

Fits into the existing [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) §7 rollout as an alternative to Step A/B's direct `POST /v1/events` + Action Gateway wiring, for sites where Fasal's tooling is Pub/Sub-native rather than calling Relay's REST API directly.

## Tests

```bash
cd examples/fasal-pubsub-gateway && go test ./...
```

`TestPublishAllCatalogEventTypes` covers all 10 catalog entries, not just `irrigation.required`. For a real end-to-end check against a running Relay + gateway pair (L12 in [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md)):

```bash
BASE=http://127.0.0.1:8080 GATEWAY=http://127.0.0.1:7080 ./scripts/fasal-pubsub-catalog-smoke.sh
```
