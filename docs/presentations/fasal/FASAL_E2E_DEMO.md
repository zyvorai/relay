# Zyvor Relay × Fasal.co — End-to-End Demo Lab

**What we are doing:** Prove to fasal.co that their Pub/Sub-shaped farm stack can stay on-prem while Zyvor Relay makes critical irrigation / disease / fertigation actions durable, single-execution, and auditable — including SQL evidence — then convert them to a PoV via https://zyvor.dev/zyvor-relay.

| Field | Value |
|-------|-------|
| Audience | fasal.co product / platform / farm-ops engineering |
| Lab host | `operator@<ephemeral-ip>` |
| Session length | ~20 minutes |
| Product CTA | https://zyvor.dev/zyvor-relay |
| Date | 2026-08-27 |
| Status | Live lab verified (scenarios + catalog smoke + SQL) |

## How to run the demo (quick)

```bash
# Pre-check
curl -sk https://<ephemeral-ip>:18080/healthz
curl -s  http://<ephemeral-ip>:18083/healthz

# Drive Pub/Sub → Relay (prints event IDs + SQL)
BASE=https://<ephemeral-ip>:18080 \
GATEWAY=http://<ephemeral-ip>:18083 \
RELAY_TLS_INSECURE=1 \
./scripts/fasal-live-demo.sh
```

Then open https://<ephemeral-ip>:18080/ (OIDC — `app-admin` / `operator`), approve irrigation, pull `farm-actions-sub`, run the printed SQL against Postgres, close on https://zyvor.dev/zyvor-relay.

Full operator steps: [DEMO_RUNBOOK.md](DEMO_RUNBOOK.md) · OpenDocument: [Zyvor-Relay-Fasal-E2E-Demo.odt](Zyvor-Relay-Fasal-E2E-Demo.odt).

---

## 1. Why this demo exists

Fasal already turns field telemetry into actionable insights (irrigate, fertigate, spray, disease risk) and can drive FasalJet controllers. Their tooling often speaks **Google Pub/Sub** semantics (topics / subscriptions / publish / pull / ack), but farms need **on-prem / edge** — not a public GCP control plane.

Failures that hurt:

1. Lost alerts after “accepted” on a flaky network → dry crop / missed disease window  
2. Double irrigation / fertigation after retries → water, nutrient, crop damage  
3. “Done” without evidence → ops thinks the valve opened when it did not  

**Zyvor Relay** sits beside Fasal as the reliability control plane:

> Never lose an accepted event. Never knowingly execute a critical side effect twice. Never call an action successful until the expected outcome is verified.

Fasal keeps agronomy + automation IP. Zyvor proves Accept → Notify → Ack → Act → Verify.

---

## 2. What we show (story arc)

```
relay-edge (:18086)              Fasal publisher (Pub/Sub SDK / REST)
  seasons · sites/zones ·          │
  devices · contacts · probes      │
        │  stamp farm domain IDs   │
        └──────────────────┬───────┘
                           ▼
 Pub/Sub compatibility gateway  (:18083 / :17051)
        │  POST /v1/events  (season_id / site_id / zone / fasal_device_id / verification_probe)
        ▼
 Zyvor Relay console + API  (:18080 TLS)
        │
        ├──────────────► Postgres ledger (:15432)
        │
        │  operator approve
        ▼
 Action Gateway on same gateway (:18083 /v1/actions)
        │
        ▼
 farm-actions-sub  ← FasalJet / pull worker acks
```

Farm-domain companion: sibling repo **relay-edge** (lab `:18086`). Relay does not store seasons/plots/devices; edge stamps them before publish.

Conversion close: leave them on **https://zyvor.dev/zyvor-relay** with a 1-week edge PoV offer.

AgentOps is **out of the main path** (optional 30s teaser only if asked).

---

## 3. Live lab surfaces

| Surface | URL / endpoint | Auth |
|---------|----------------|------|
| Relay operator console | https://<ephemeral-ip>:18080/ | OIDC (`app-admin` / `operator`) — self-signed TLS |
| Pub/Sub REST + Action Gateway | http://<ephemeral-ip>:18083/ | `GATEWAY_AUTH_TOKEN` (`/tmp/lab-gateway.token`) |
| Pub/Sub gRPC | `<ephemeral-ip>:17051` | same shared secret metadata |
| fasaljet-adapter (Act + telemetry) | http://<ephemeral-ip>:18091/ | stub mode (live needs customer keys) |
| Mailpit | http://<ephemeral-ip>:18025/ | lab email capture (escalation) |
| relay-edge (farm domain) | http://<ephemeral-ip>:18086/ | seasons, sites/zones, devices, contacts, probes |
| Relay health | `curl -k https://<ephemeral-ip>:18080/healthz` | — |
| Gateway health | `curl http://<ephemeral-ip>:18083/healthz` | — |
| Edge health | `curl http://<ephemeral-ip>:18086/healthz` | — |
| Lab suite | `./scripts/lab-prod-all.sh` | PASS=10 |
| Postgres | host `127.0.0.1:15432` (SSH + podman) | user/db `relay` / password `relay` |

**Project resource names:** `projects/fasal-onprem/topics/<event-type>`  
**Topic name = Relay event type** (e.g. `irrigation.required`, `disease.risk.critical`).

### Host layout

| Piece | Location |
|-------|----------|
| Relay (postgres-tagged) | `~/.deployments/zyvor-relay-enterprise` · `:18080` · `RELAY_STORAGE=postgres` |
| Postgres 16 | podman container `fasal-demo-pg` · host port `15432` |
| Pub/Sub gateway | `~/.deployments/fasal-demo/bin/fasal-pubsub-gateway` · HTTP `:18083` · gRPC `:17051` · `GATEWAY_AUTH_TOKEN` + `RELAY_TLS_INSECURE=1` |
| fasaljet-adapter | `~/.deployments/fasaljet-adapter` · `:18091` · stub Act/Verify |
| relay-edge | `~/.deployments/zyvor-relay-edge` · `:18086` · seasons/sites/zones/devices → gateway → Relay |

Gateway implementation on this lab: Go `examples/fasal-pubsub-gateway` (same Fasal wire contract as Rust `relay-pubsub` with `RELAY_BACKEND=relay-events`).

---

## 4. Event catalog (what Fasal publishes)

### Critical / action-gated

| Topic (= event type) | Typical command |
|----------------------|-----------------|
| `irrigation.required` | `irrigation.start` |
| `soil.moisture.critical` | `irrigation.start` |
| `fertigation.required` | `fertigation.start` |
| `disease.risk.critical` | `inspection.create` |
| `device.control.required` | `pump.start` |

### Advisory / notify-only

`crop.advisory`, `weather.advisory`, `spray.advisory`, `frost.alert`, `pest.advisory`

Message attributes map to Relay: `severity`, `source`, `idempotency_key`; JSON `data` → event payload. Duplicate publishes with the same idempotency key are suppressed in Postgres (`relay_counters.duplicate_suppressed`).

---

## 5. One-command demo driver

From the Zyvor Relay repo:

```bash
BASE=https://<ephemeral-ip>:18080 \
GATEWAY=http://<ephemeral-ip>:18083 \
RELAY_TLS_INSECURE=1 \
./scripts/fasal-live-demo.sh
```

This script:

1. Health-checks Relay + gateway  
2. Publishes `irrigation.required` + `disease.risk.critical` via Pub/Sub REST  
3. Prints console URL + live event IDs  
4. Re-publishes the same irrigation key (duplicate suppress)  
5. Prints SQL with those IDs filled in  

---

## 6. Twenty-minute talk track

### 0–2 min — Stakes

Lost irrigation alert / double fertigation destroys crop and trust. Fasal keeps agronomy IP; Zyvor owns the reliability loop. Optional PDFs: Edge Stack + Control Loop decks in `docs/presentations/fasal/`.

### 2–6 min — “Your Pub/Sub, no GCP”

List topics / publish `irrigation.required`. Message: **zero Fasal app rewrite beyond pointing the Pub/Sub client at this gateway** (no public Google project).

### 6–12 min — Relay console control loop

1. Open https://<ephemeral-ip>:18080/ → OIDC Sign in (`app-admin` / `operator`)  
2. Overview → event moves toward `awaiting_ack`  
3. Approve in UI  
4. Pull actions:

```bash
curl -s -X POST \
  http://<ephemeral-ip>:18083/v1/projects/fasal-onprem/subscriptions/farm-actions-sub:pull \
  -H 'content-type: application/json' -d '{"maxMessages":5}'
```

5. Show duplicate suppress on dashboard  
6. Contrast irrigation (action) vs advisory (notify-only)

### 12–17 min — SQL evidence (the jump)

```bash
ssh operator@<ephemeral-ip>
podman exec -it fasal-demo-pg psql -U relay -d relay
```

```sql
SELECT id, type, state, idempotency_key, accepted_at, updated_at
FROM relay_events
WHERE type = 'irrigation.required'
ORDER BY accepted_at DESC LIMIT 5;

SELECT event_id, actor, decision, created_at
FROM relay_acks ORDER BY created_at DESC LIMIT 5;

SELECT event_id, command, idempotency_key, state, provider_id
FROM relay_actions ORDER BY created_at DESC LIMIT 5;

SELECT event_id, state, evidence, observed_at
FROM relay_verifications ORDER BY observed_at DESC LIMIT 5;

SELECT name, value FROM relay_counters
WHERE name = 'duplicate_suppressed';
```

Narration: “This is not a dashboard illusion — the farm action has a ledger.”

### 17–20 min — Close → zyvor.dev

One-liner product lines, then CTA: https://zyvor.dev/zyvor-relay · offer a **1-week edge PoV** with their Pub/Sub client pointed at the gateway.

---

## 7. Pre-flight checklist

```bash
curl -sk https://<ephemeral-ip>:18080/healthz
curl -s  http://<ephemeral-ip>:18083/healthz

BASE=https://<ephemeral-ip>:18080 RELAY_TLS_INSECURE=1 \
  ./scripts/fasal-scenarios.sh

BASE=https://<ephemeral-ip>:18080 \
GATEWAY=http://<ephemeral-ip>:18083 \
RELAY_TLS_INSECURE=1 \
  ./scripts/fasal-pubsub-catalog-smoke.sh
```

Last verified dry-run (2026-08-27):

- `fasal-live-demo.sh` → DEMO_READY  
- `fasal-scenarios.sh` → PASS  
- Catalog smoke → all 10 Fasal event types PASS  
- SQL → events, actions, `duplicate_suppressed ≥ 1`  

---

## 8. Redeploy notes

Relay (postgres + action target → gateway):

```bash
BUILD_TAGS=postgres RELAY_PORT=18080 RELAY_STORAGE=postgres \
  DATABASE_URL='postgres://relay:relay@127.0.0.1:15432/relay?sslmode=disable' \
  RELAY_ACTION_TARGETS='farm-controller=http://127.0.0.1:18083/v1/actions' \
  ./scripts/deploy-remote.sh <ephemeral-ip> operator --quick
```

Gateway env essentials: `RELAY_BASE_URL=https://127.0.0.1:18080`, `RELAY_AUTH_TOKEN=demo-token`, `RELAY_TLS_INSECURE=1`, `GATEWAY_HTTP_ADDR=0.0.0.0:18083`, `GATEWAY_GRPC_ADDR=0.0.0.0:17051`.

Postgres: podman `fasal-demo-pg` with migrations from `backend/migrations/*.sql`.

---

## 9. Related documents in the repo

| Doc | Role |
|-----|------|
| `docs/presentations/fasal/DEMO_RUNBOOK.md` | Operator one-pager for the live session |
| `docs/FASAL_ACCOMMODATION.md` | Full customer accommodation plan |
| `docs/FASAL_PUBSUB_GATEWAY.md` | Pub/Sub gateway wire contract |
| `docs/ACTION_GATEWAY_CONTRACT.md` | Action Gateway HTTP contract |
| `docs/presentations/fasal/*.pdf` | Color decks for the room |

---

## 10. Honest boundaries (say if asked)

- Stub / mock verify on PoV unless Week-2 FasalJet live credentials are wired  
- Exact schema of Fasal’s production publishers is confirmed at integration time (mapping isolated in one gateway function)  
- Lab gateway is unauthenticated by design for the PoV network — production needs tokens + network policy  
- This is PoV Ready + lab production posture, not a contractual SLA · Customer Production Ready needs their CA/creds — [CUSTOMER_RELEASE.md](../../CUSTOMER_RELEASE.md)

---

*Zyvor AI Labs · Zyvor Relay · Confidential customer demo material*
