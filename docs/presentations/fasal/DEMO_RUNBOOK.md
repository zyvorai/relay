# Fasal.co live demo runbook → zyvor.dev

**Host:** `operator@<ephemeral-ip>`  
**Audience:** fasal.co product / platform engineering  
**Length:** ~20 minutes  
**CTA:** [https://zyvor.dev/zyvor-relay](https://zyvor.dev/zyvor-relay)

AgentOps (`:18090` elsewhere) is **not** in this path unless they ask.

## How to run the demo

### 1. Pre-check

```bash
curl -sk https://<ephemeral-ip>:18080/healthz
curl -s  http://<ephemeral-ip>:18083/healthz
curl -s  http://<ephemeral-ip>:18086/healthz   # relay-edge (seasons/sites/zones/devices/…)
```

All three should return ok.

### 2. Drive events from your laptop

```bash
cd /path/to/relay   # this repo

BASE=https://<ephemeral-ip>:18080 \
GATEWAY=http://<ephemeral-ip>:18083 \
RELAY_TLS_INSECURE=1 \
./scripts/fasal-live-demo.sh
```

The script publishes irrigation + disease, prints event IDs, re-publishes for duplicate suppress, and prints SQL with those IDs filled in.

### 3. Show it live (~20 min)

1. **Console:** https://<ephemeral-ip>:18080/ → **OIDC Sign in** (Keycloak users `app-admin` / `operator`; accept self-signed cert). Demo login is disabled on the lab (`RELAY_DEMO=false`).
2. Find the irrigation event → **Approve**.
3. **Pull actions:**

```bash
curl -s -X POST \
  http://<ephemeral-ip>:18083/v1/projects/fasal-onprem/subscriptions/farm-actions-sub:pull \
  -H 'content-type: application/json' -d '{"maxMessages":5}'
```

4. **SQL ledger:**

```bash
ssh operator@<ephemeral-ip>
podman exec -it fasal-demo-pg psql -U relay -d relay
```

Paste the SQL block printed by `fasal-live-demo.sh` (or the queries in [SQL evidence](#12-17--sql-evidence) below).

5. **Close:** https://zyvor.dev/zyvor-relay

Optional dry-run before the meeting:

```bash
BASE=https://<ephemeral-ip>:18080 RELAY_TLS_INSECURE=1 ./scripts/fasal-scenarios.sh
BASE=https://<ephemeral-ip>:18080 GATEWAY=http://<ephemeral-ip>:18083 RELAY_TLS_INSECURE=1 \
  ./scripts/fasal-pubsub-catalog-smoke.sh
```

OpenDocument brief (same story): [Zyvor-Relay-Fasal-E2E-Demo.odt](Zyvor-Relay-Fasal-E2E-Demo.odt).  
Non-tech PDF with diagrams: [Zyvor-Relay-Fasal-Demo-Explained.pdf](Zyvor-Relay-Fasal-Demo-Explained.pdf).  
Technical PDF (ports, contracts, SQL, redeploy): [Zyvor-Relay-Fasal-Demo-Technical.pdf](Zyvor-Relay-Fasal-Demo-Technical.pdf).

---

## URLs & credentials

| Surface | URL | Auth |
|---------|-----|------|
| Relay console | https://<ephemeral-ip>:18080/ | OIDC (`app-admin` / `operator`) — self-signed TLS |
| Pub/Sub REST | http://<ephemeral-ip>:18083/ | `GATEWAY_AUTH_TOKEN` (see `/tmp/lab-gateway.token`) |
| Pub/Sub gRPC | `<ephemeral-ip>:17051` | plaintext emulator-style |
| Mailpit (email) | http://<ephemeral-ip>:18025/ | lab SMTP capture |
| fasaljet-adapter | http://<ephemeral-ip>:18091/ | stub Act + telemetry (Week-2 live needs customer keys) |
| relay-edge (farm domain) | http://<ephemeral-ip>:18086/ | seasons, sites/zones, devices, contacts, probes |
| Health Relay | `curl -k https://<ephemeral-ip>:18080/healthz` | — |
| Health gateway | `curl http://<ephemeral-ip>:18083/healthz` | — |
| Health edge | `curl http://<ephemeral-ip>:18086/healthz` | — |
| Full lab suite | `./scripts/lab-prod-all.sh` | PASS=10 target |
| Postgres | `127.0.0.1:15432` on host (SSH / podman) | `relay` / `relay` / db `relay` |

Gateway binary on this lab: Go [`examples/fasal-pubsub-gateway`](../../../examples/fasal-pubsub-gateway) (same Fasal wire contract as Rust `relay-pubsub` `relay-events` backend). `RELAY_TLS_INSECURE=1` for the self-signed Relay cert.

Project resource names: `projects/fasal-onprem/topics/<event-type>`.

## Optional — farm-domain publish (relay-edge)

**relay-edge** (`~/.deployments/relay-edge`, [github.com/zyvorai/relay-edge](https://github.com/zyvorai/relay-edge)) owns seasons, sites/zones, devices, contacts, telemetry probes, and growth stages. Relay stays control-loop-only; edge stamps `season_id` / `site_id` / `zone` / `fasal_device_id` / recipients / `verification_probe` on every publish.

```bash
# From sibling repo github.com/zyvorai/relay-edge (or /path/to/tt/relay-edge)
EDGE=http://<ephemeral-ip>:18086 ./scripts/smoke.sh
```

Creates site → zone (+ probe) → contact + routing → device → season → open → stage → advisory → `irrigation.required` via gateway. Relay events show stamped IDs in the payload.

Redeploy:

```bash
cd /path/to/relay-edge
# Optional: RELAY_AUTH_TOKEN from Relay scripts/lib/auth.sh
./scripts/deploy-remote.sh <ephemeral-ip> operator
```

## One-command driver

From the Relay repo:

```bash
BASE=https://<ephemeral-ip>:18080 \
GATEWAY=http://<ephemeral-ip>:18083 \
RELAY_TLS_INSECURE=1 \
./scripts/fasal-live-demo.sh
```

Prints event IDs + ready-to-paste SQL.

## Talk track (20 min)

### 0–2 — Stakes

Lost irrigation alert / double fertigation after retry destroys crop and trust.  
Fasal keeps agronomy IP; Zyvor owns Accept → Notify → Ack → Act → Verify.

Decks: [Zyvor-for-Fasal-Edge-Stack.pdf](Zyvor-for-Fasal-Edge-Stack.pdf), [Zyvor-Relay-Fasal-Control-Loop.pdf](Zyvor-Relay-Fasal-Control-Loop.pdf).

### 2–6 — Your Pub/Sub, no GCP

```bash
curl -s http://<ephemeral-ip>:18083/v1/projects/fasal-onprem/topics | python3 -m json.tool | head
```

Publish `irrigation.required` (script does this). Message: **zero app rewrite beyond endpoint**.

### 6–12 — Relay console

1. Open https://<ephemeral-ip>:18080/ → OIDC Sign in (`app-admin` or `operator`)
2. Overview → event `awaiting_ack`
3. Approve in UI
4. Pull action queue:

```bash
curl -s -X POST http://<ephemeral-ip>:18083/v1/projects/fasal-onprem/subscriptions/farm-actions-sub:pull \
  -H 'content-type: application/json' -d '{"maxMessages":5}'
```

5. Re-publish same `idempotency_key` → duplicate suppressed on dashboard  
6. Contrast `disease.risk.critical` / advisory (notify) vs irrigation (action)

### 12–17 — SQL evidence

```bash
ssh operator@<ephemeral-ip>
podman exec -it fasal-demo-pg psql -U relay -d relay
```

```sql
SELECT id, type, state, idempotency_key, accepted_at, updated_at
FROM relay_events WHERE type = 'irrigation.required'
ORDER BY accepted_at DESC LIMIT 5;

SELECT event_id, actor, decision, created_at FROM relay_acks
ORDER BY created_at DESC LIMIT 5;

SELECT event_id, command, idempotency_key, state, provider_id
FROM relay_actions ORDER BY created_at DESC LIMIT 5;

SELECT event_id, state, evidence, observed_at
FROM relay_verifications ORDER BY observed_at DESC LIMIT 5;

SELECT name, value FROM relay_counters WHERE name = 'duplicate_suppressed';
```

Line: “This is not a dashboard illusion — the farm action has a ledger.”

### 17–20 — Close → zyvor.dev

**Never lose an accepted event. Never knowingly execute twice. Never call success without verify.**

CTA: https://zyvor.dev/zyvor-relay — offer a **1-week edge PoV** (their Pub/Sub client → this gateway).

## Pre-flight

```bash
curl -sk https://<ephemeral-ip>:18080/healthz
curl -s  http://<ephemeral-ip>:18083/healthz
BASE=https://<ephemeral-ip>:18080 RELAY_TLS_INSECURE=1 ./scripts/fasal-scenarios.sh
BASE=https://<ephemeral-ip>:18080 GATEWAY=http://<ephemeral-ip>:18083 RELAY_TLS_INSECURE=1 \
  ./scripts/fasal-pubsub-catalog-smoke.sh
# or from relay-pubsub repo:
# BASE=... GATEWAY=... ./scripts/fasal-catalog-smoke.sh
```

## Stack layout on host

| Piece | Where |
|-------|--------|
| Relay | `~/.deployments/zyvor-relay-enterprise` · `:18080` TLS · `RELAY_STORAGE=postgres` |
| Postgres | podman `fasal-demo-pg` · host `:15432` |
| relay-pubsub gateway | `~/.deployments/fasal-demo/bin/fasal-pubsub-gateway` · HTTP `:18083` · gRPC `:17051` · `RELAY_TLS_INSECURE=1` |

Redeploy Relay:

```bash
BUILD_TAGS=postgres RELAY_PORT=18080 RELAY_STORAGE=postgres \
  DATABASE_URL='postgres://relay:relay@127.0.0.1:15432/relay?sslmode=disable' \
  RELAY_ACTION_TARGETS='farm-controller=http://127.0.0.1:18083/v1/actions' \
  ./scripts/deploy-remote.sh <ephemeral-ip> operator --quick
```
