# Running at the edge when the link is unreliable

A site with a flaky uplink still has to accept every event. `relay-agent` is a small service that runs **next to your devices and PLCs**. It writes each event to local disk before answering, then forwards it to the central Relay whenever the link allows, with the same idempotency key. An outage loses nothing, and a retry never creates a second event.

```text
 sensor / PLC / gateway ──▶ relay-agent (local disk spool) ──▶ central Relay
        POST /v1/events        202 once it is on disk            POST /v1/events
                               retries until Relay says 2xx      same idempotency_key
```

## What it guarantees

| Situation | What happens |
|---|---|
| The link is down | The agent still answers `202` (after fsync). Events queue on disk. It probes the uplink with backoff (1s, 2s, 4s ... capped at 30s), so it notices the link returning within about 30 seconds. |
| The agent is killed or the box loses power | Queued events are still on disk and are sent on the next start. An event is on disk before the sender is told it was accepted. |
| A response is lost after Relay accepted an event | The agent retries with the same key; Relay returns the original event (`200`, duplicate). **No second event.** |
| The sender sends no idempotency key | The agent mints one (`edge-…`), stores it with the event, and uses the same one on every retry. |
| The sender retries the same key | While the first copy is still queued the agent answers `200 duplicate` and keeps one copy. |
| The spool is full | The agent answers `503` with `Retry-After`. It never drops an accepted event to make room. |
| Relay refuses an event for what is in it (`400`, `413`, `422`, e.g. a payload schema violation) | The event is set aside in `rejected/` with the reason and is not retried. |
| The API key is wrong or revoked (`401`, `403`) | Events stay queued, `auth_blocked` is reported, and the agent keeps trying once a minute so a corrected key takes effect without losing anything. |
| An event has waited longer than `AGENT_MAX_AGE` | It is set aside in `expired/`, not deleted, and logged. |

Tested with real binaries by `scripts/edge-spool-test.sh`, which freezes the Relay mid-flight (so some requests are processed after the agent gave up on them), kills and restarts the agent, and checks every event arrives exactly once.

**Order** is oldest first, but with `AGENT_WORKERS` above 1 two events can be delivered out of order. Relay does not depend on order.

## Setup

1. Create a service-account key on the central Relay (**Settings → API keys**, role *operator*). It can accept events and nothing that manages keys.
2. Run the agent at the edge:

```bash
AGENT_UPSTREAM=https://relay.example \
AGENT_API_KEY_FILE=/etc/relay-agent/key \
AGENT_SPOOL_DIR=/var/lib/relay-agent \
relay-agent
```

3. Point your devices at `http://127.0.0.1:8085/v1/events` instead of the central Relay. The body is the same as `POST /v1/events`.

`relay-agent` is in every release tarball. A systemd unit:

```ini
[Unit]
Description=Zyvor Relay edge agent
After=network-online.target

[Service]
User=relay-agent
EnvironmentFile=/etc/relay-agent/agent.env
ExecStart=/usr/local/bin/relay-agent
Restart=always
StateDirectory=relay-agent
ProtectSystem=strict
ReadWritePaths=/var/lib/relay-agent
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
```

## Settings

| Variable | Default | Meaning |
|---|---|---|
| `AGENT_UPSTREAM` | (required) | Central Relay base URL |
| `AGENT_API_KEY` / `AGENT_API_KEY_FILE` | | Service-account key. Prefer the file: it keeps the key out of the process list |
| `AGENT_LISTEN` | `127.0.0.1:8085` | Local address. Loopback by default |
| `AGENT_LOCAL_TOKEN` / `_FILE` | | Bearer token local senders must present. **Required** when `AGENT_LISTEN` is not loopback, otherwise anyone on the network could send events with the agent's credentials. The agent refuses to start without it |
| `AGENT_SPOOL_DIR` | `./relay-agent-spool` | Where events wait. Use a persistent disk |
| `AGENT_MAX_EVENTS` | `100000` | Refuse (503) beyond this many pending |
| `AGENT_MAX_BYTES` | `268435456` | ...or this many bytes |
| `AGENT_MAX_AGE` | `72h` | Set aside events pending longer than this (`0` = never) |
| `AGENT_WORKERS` | `4` | Concurrent forwards |
| `AGENT_FORWARD_TIMEOUT` | `15s` | Per-request timeout to the central Relay |
| `AGENT_TLS_INSECURE` | `false` | Skip TLS verification (lab only) |

Invalid values stop the agent at startup with a message; they are never silently replaced by defaults.

## Watching it

- `GET /v1/spool` (with the local token if set): `pending`, `bytes`, `oldest_age_seconds`, `rejected`, `expired`, `corrupt`, `upstream_reachable`, `auth_blocked`, `last_success`, `last_error`, `forwarded`, `failures`.
- `GET /metrics`: the same as Prometheus gauges (`relay_agent_spool_pending`, `relay_agent_spool_oldest_age_seconds`, `relay_agent_upstream_up`, `relay_agent_auth_blocked`, ...). Alert on `relay_agent_upstream_up == 0` for longer than your tolerance, on `relay_agent_spool_oldest_age_seconds` approaching `AGENT_MAX_AGE`, and on `relay_agent_auth_blocked == 1`.
- `GET /healthz`: liveness, no token needed.

The agent exposes **only** event intake and these status endpoints. It is not a proxy to the central Relay, so its credentials cannot be used for anything else.

## Things to know

- **The idempotency window.** Relay recognises a repeated key only while it still has the original event. If you enable [retention](DEPLOYMENT.md#data-retention-and-export), keep the window (minimum 7 days) longer than `AGENT_MAX_AGE`, so a very old queued event cannot be mistaken for a new one.
- **Rejected and expired events** are kept as JSON files under `rejected/` and `expired/` in the spool directory. They are never deleted for you. Fix the cause and re-send them with `curl`, or discard them.
- **Corrupt files** (a disk fault, a hand edit) are moved to `corrupt/`, never deleted, and counted in `corrupt`.
- **One spool directory per agent.** Do not point two agents at the same directory.
- The agent forwards over the same API as any client, so everything Relay checks on `POST /v1/events` (rate limits, payload schemas, the tenant of the key) applies. A rate-limited forward (`429`) is retried, honouring `Retry-After`.
- This is store-and-forward for **events going up**. Notifying people, acknowledgements and actions still happen on the central Relay; for decisions that must keep working with no uplink at all, run a Relay on site (see [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md)).
