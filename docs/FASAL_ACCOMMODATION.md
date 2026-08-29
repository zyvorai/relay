# Accommodating fasal.co with Zyvor Relay

**Product:** Zyvor Relay — on-prem / edge reliability control plane  
**GitHub:** [zyvorai/relay](https://github.com/zyvorai/relay) · **Naming:** [NAMING.md](NAMING.md)  
**Customer context:** [fasal.co](https://fasal.co/) — AI + IoT precision horticulture (irrigation, fertigation, disease/pest prediction, soil moisture, mobile advisories)  
**Audience:** Fasal product, platform, and farm-ops engineering  
**Date:** 2026-08-25  

**Colorful presentation PDFs** (for customer sessions):

| Deck | Path |
|------|------|
| Lightweight edge stack (k3s + Relay) | [presentations/fasal/Zyvor-for-Fasal-Edge-Stack.pdf](presentations/fasal/Zyvor-for-Fasal-Edge-Stack.pdf) |
| Control loop deep dive | [presentations/fasal/Zyvor-Relay-Fasal-Control-Loop.pdf](presentations/fasal/Zyvor-Relay-Fasal-Control-Loop.pdf) |

Rebuild: `make fasal-pdfs` (also copies to Desktop).

> This document is an **accommodation and integration plan**, not a contractual SLA. Zyvor Relay’s hard product lines remain: never lose an accepted event; never knowingly double-execute a critical side effect; never mark verified without evidence.

---

## 1. Executive summary

Fasal already turns field telemetry into **actionable insights** (irrigate, fertigate, spray, protect from frost) delivered on mobile via push / SMS / email, and can drive **FasalJet / FasalJet Pro** controllers.

Zyvor Relay sits **beside** that stack as the reliability control plane for the moments that must not fail quietly:

| Fasal capability | Relay accommodation |
|------------------|---------------------|
| Irrigation / fertigation automation | Durable `*.required` events → notify → farmer/operator **ack** → idempotent controller command → **verify** telemetry |
| Disease / pest prediction | Critical risk events with escalation if unread |
| Spray / crop / weather advisories | Durable notify-only policies (no physical action gate) |
| Multi-channel alerts (app, SMS, email) | Initial FCM + timed SMS/email escalation; **one async job per channel** so a slow/failing SMS does not block FCM |
| Edge / low-connectivity farms | On-prem / k3s / edge VM deploy — no public-cloud control plane required |
| Audit / ops console | Event timeline, notifications, actions, verifications, DLQ |

**Outcome:** Fasal keeps agronomy + automation IP; Relay proves that critical farm actions were accepted, seen, approved, executed once, and verified.

---

## 2. Why Relay for Fasal

Farm automation failures are expensive and physical:

1. **Lost alerts** after “accepted” in a flaky network → dry crop / disease window missed.  
2. **Double irrigation / fertigation** after retries → water, nutrient, and crop damage.  
3. **“Done” without evidence** → ops thinks the valve opened when it did not.

Relay’s Accept → Notify → Ack → Act → Verify loop maps directly onto FasalJet-style control and Main Unit advisories.

---

## 3. Architecture fit

```
Fasal sensors / Main Unit / models / relay-edge (seasons · sites · zones · devices · contacts)
        │  (events; edge stamps season_id / site_id / zone / fasal_device_id / recipients / probe)
        ▼
 Zyvor Relay (edge or regional)
   Accept → Outbox → Notify (FCM/SMS/email)
                 → Ack (farmer / agronomist / ops)
                 → Act (Action Gateway → FasalJet / farm-controller)
                 → Verify (soil moisture / flow / valve telemetry)
        │
        ▼
 Operator console + Prometheus + DLQ
```

Growing seasons, plots, device inventory, and notify routing belong in **relay-edge** (lab `:18086`), not in Relay’s control loop. See sibling repo `github.com/zyvorai/relay-edge`.

**Deployment options for Fasal sites**

| Tier | When | How |
|------|------|-----|
| Laptop PoV | Sales / engineering demo | `go run ./cmd/relay` · demo/demo |
| Zyvor lab `212` | Partner / Fasal live | OIDC · Postgres · Pub/Sub `:18083` · Mailpit notify · `lab-prod-all.sh` |
| Edge VM | Single farm / pack-house | `make deploy-remote H=… U=…` |
| Docker | Appliance image | `docker compose up` |
| k3s | Multi-plot / regional edge | `make deploy-edge-k8s` · Postgres + Action Gateway |

Default demo tenant: `fasal-demo` / `fasal-edge`. Action target: `farm-controller` → mock or real HTTP Action Gateway.

---

## 4. Event & policy model (Fasal catalog)

### 4.1 Critical farm action policy (`pol_critical_farm`)

Requires: FCM → ack (timeout) → SMS/email escalate → approval → idempotent act → verify.

Approval can stay **native** (default) or use **`decision_backend: forge`** when Forge is co-located — AI recommends, a human freezes/attests a Decision Record, then Relay Action Gateway acts. See [ARCHITECTURE.md](ARCHITECTURE.md#approval-backends-native-vs-forge).

| Event type | Fasal source | Action command (example) |
|------------|--------------|--------------------------|
| `irrigation.required` | Irrigation advisory / FasalJet | `irrigation.start` |
| `soil.moisture.critical` | Soil Moisture Unit | `irrigation.start` |
| `fertigation.required` | FasalJet Pro | `fertigation.start` |
| `disease.risk.critical` | Disease / pest models | `inspection.create` (or spray program) |
| `device.control.required` | Pump / valve / hub | `pump.start` / valve commands |

### 4.2 Advisory policy (`pol_advisory`)

Notify-only (durable). No ack gate, no physical action.

| Event type | Fasal source |
|------------|--------------|
| `crop.advisory` | Growth stage / GDD |
| `weather.advisory` | Main Unit weather |
| `spray.advisory` | Spray window |
| `frost.alert` | Microclimate frost risk |
| `pest.advisory` | Pest model |

### 4.3 Simulator scenarios (`POST /v1/simulate/{scenario}`)

| Scenario | Class | Proves |
|----------|-------|--------|
| `irrigation-critical` | Critical | Full loop → verified |
| `disease-critical` | Critical | Disease path → verified |
| `fertigation-critical` | Critical | Fertigation command path |
| `soil-moisture-critical` | Critical | Soil-triggered irrigation |
| `pump-control` | Critical | Device/pump control |
| `spray-advisory` | Advisory | Notify-only |
| `frost-alert` | Advisory | High-severity advisory |
| `crop-advisory` | Advisory | Crop insight notify |
| `weather-advisory` | Advisory | Weather notify |
| `notification-failure` | Failure | Provider fail → retry / escalate path |
| `verification-failure` | Failure | Never mark verified without evidence |
| *(script)* escalate no-ack | Failure/UX | FCM → SMS → email |

---

## 5. Integration steps (how Fasal accommodates Relay)

### Step A — Emit events from Fasal services

From irrigation/disease/advisory services, `POST /v1/events` with:

```json
{
  "type": "irrigation.required",
  "source": "Karnataka / Farm 184 / Zone A4",
  "severity": "critical",
  "idempotency_key": "fasal/irrigation/184/A4/2026-08-25T06:00",
  "data": {
    "recipient": "<fcm-device-token>",
    "sms_recipient": "+91…",
    "email_recipient": "farmer@…",
    "recommended_action": {
      "target": "farm-controller",
      "command": "irrigation.start",
      "payload": { "zone": "A4", "duration_minutes": 15, "fasal_device_id": "…" }
    },
    "verification_delay_seconds": 30
  }
}
```

Use a **stable idempotency key** per farm/zone/window so retries never create duplicate work.

**On-prem alternative (Pub/Sub-native tooling, no public cloud):** if Fasal's services are already built against Google Pub/Sub client libraries rather than calling Relay's REST API directly, both Step A and Step B can instead go through [examples/fasal-pubsub-gateway](../examples/fasal-pubsub-gateway) — a local Pub/Sub-protocol-compatible endpoint that translates onto this same `POST /v1/events` / Action Gateway contract underneath. See [FASAL_PUBSUB_GATEWAY.md](FASAL_PUBSUB_GATEWAY.md).

### Step B — Wire Action Gateway to FasalJet

Point `RELAY_ACTION_TARGETS` at an adapter that:

1. Honors `Idempotency-Key` (Relay gateway persists before side effect).  
2. Calls FasalJet / controller APIs to open valves / start fertigation / start pumps.  
3. Returns success/failure to Relay.

Contract: [ACTION_GATEWAY_CONTRACT.md](ACTION_GATEWAY_CONTRACT.md). **Staging without credentials:** [examples/fasaljet-adapter](../examples/fasaljet-adapter):

```bash
RELAY_ACTION_TARGETS=farm-controller=http://127.0.0.1:8091/v1/actions
RELAY_VERIFY_PROBE_URL=http://127.0.0.1:8091/v1/telemetry/A4
```

### Step C — Verification probes

After action, Relay’s verify stage should read Fasal telemetry (flow meter, soil moisture delta, valve status). Set event `data.verification_probe` (`url`, optional `json_path` / `expect`) or `RELAY_VERIFY_PROBE_URL`. Delay-only auto-verify is **PoV demo only**. Use `verification_fail` only in demos.

### Step D — Channels

| Channel | Fasal today | Relay |
|---------|-------------|-------|
| Push (app) | FCM / equivalent | `fcm` provider (mock or real) |
| SMS | Existing | escalation step |
| Email | Existing | escalation step |
| WhatsApp / Slack / Teams | Optional ops | Mock providers ready |

### Step E — Identity

- PoV: demo login  
- Production: OIDC (Keycloak / Fasal IdP) + RBAC (operator vs admin/simulator)

---

## 6. Test plan (implemented)

| Layer | Command | Covers |
|-------|---------|--------|
| Unit | `go test ./internal/demo/…` | Scenario catalog + Fasal policies |
| L5 Smoke | `scripts/smoke.sh` | Irrigation happy path |
| L6 Reliability | `scripts/reliability-matrix.sh` | Idempotency, notify/verify fail, disease |
| Notify flood | `scripts/notify-flood.sh` | Bulk advisory accept + async drain |
| L7 UX API | `scripts/ux-api-matrix.sh` | Console contracts |
| **L10 Fasal** | `scripts/fasal-scenarios.sh` | Full Fasal scenario matrix + escalation |

Remote example:

```bash
RELAY_TLS_INSECURE=1 BASE=https://<ephemeral-ip>:18080 ./scripts/fasal-scenarios.sh
```

Redeploy after scenario catalog changes:

```bash
RELAY_PORT=18080 ./scripts/deploy-remote.sh <ephemeral-ip> operator --quick --build-local
```

---

## 7. Rollout recommendation

1. **Week 0** — PoV on edge VM with mock farm-controller (this repo’s default).  
2. **Week 1** — Map 2–3 live Fasal event types (irrigation + disease + spray advisory).  
3. **Week 2** — Action Gateway adapter to FasalJet staging; verification from soil/flow.  
4. **Week 3** — OIDC, DLQ runbooks, reliability evidence sheet for one pilot farm.  
5. **Scale** — k3s regional edge; per-tenant policies; Prometheus alerts on DLQ / breaker open.

Executable checklist + exit criteria: [FASAL_PILOT_WEEKS.md](FASAL_PILOT_WEEKS.md) · customer deploy: [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md).

---

## 8. What Relay does *not* replace

- Agronomy models, disease prediction, GDD, spray windows (stay in Fasal).  
- Sensor firmware / Main Unit / Soil Moisture Unit hardware.  
- Farmer-facing mobile UX (Fasal app remains primary).  
- Contractual uptime SLO marketing — Relay is a **reliability control plane**, not a 99.99% promise.

---

## 9. Evidence checklist (pilot farm)

- [ ] Irrigation critical → verified with telemetry evidence  
- [ ] Fertigation critical → single execution under retry storm  
- [ ] Disease critical → escalation if unread  
- [ ] Spray/frost advisory → durable notify, no false “valve opened”  
- [ ] Notification provider outage → retry / escalate, no silent drop  
- [ ] Verification failure → never `verified`  
- [ ] DLQ list / replay exercised  
- [ ] Correlation IDs visible in logs/metrics  

Fill [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) after pilot chaos runs.

---

## 10. References

- [ARCHITECTURE.md](ARCHITECTURE.md) · [DEPLOYMENT.md](DEPLOYMENT.md) · [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) · [NAMING.md](NAMING.md)  
- [UX.md](UX.md) · [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md)  
- Policies sample: `k8s/reliabilitypolicy-fasal.yaml` · `docs/fasal-critical-policy.yaml`  
- Product site: https://zyvor.dev/zyvor-relay · Fasal: https://fasal.co/ · Repo: https://github.com/zyvorai/relay  

---

*ZyvorAI Labs Private Limited · Zyvor Relay · Confidential customer accommodation plan*
