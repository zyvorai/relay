# Fasal pilot weeks — Zyvor Relay

Executable Week 1–3 plan from [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) §7.  
Master deploy checklist: [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md).

| Week | Goal | Exit criteria |
|------|------|---------------|
| **0** | PoV + Zyvor lab prod posture | Demo PoV **or** Zyvor `212` lab (`lab-prod-all` PASS=10: OIDC, Postgres, live notify, chaos) |
| **1** | Live event map | 2–3 real Fasal event types accepted with policies |
| **2** | Live Act + Verify | FasalJet staging + telemetry probe |
| **3** | Identity + evidence | Customer OIDC/RBAC, DLQ runbook, filled evidence for one farm |

---

## Week 0 — PoV / Zyvor lab (already shippable)

- Laptop: demo auth; mock notify / stub Action Gateway OK  
- Zyvor reference lab (`<ephemeral-ip>`): OIDC, Postgres, Pub/Sub gateway, Mailpit notify — `./scripts/lab-prod-all.sh`  
- Run: `scripts/fasal-scenarios.sh`, optional `scripts/fasal-live-demo.sh`  
- Language: **PoV / pilot lab**; Customer Production Ready still needs their CA + Jet creds — [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md)

---

## Week 1 — Map 2–3 live Fasal event types

Do **not** rely only on the demo catalog. Map Fasal’s real publish schema.

| # | Suggested type | Relay policy intent | Ack? | Act? | Verify? |
|---|----------------|---------------------|------|------|---------|
| 1 | Irrigation required (zone) | Critical → notify → ack → actuate valve | Yes | Yes (`irrigation.start`) | Soil / flow / valve |
| 2 | Disease / pest risk | Critical notify + escalate if unread | Yes | No (or advisory only) | N/A or ack-only |
| 3 | Spray / crop advisory | Notify-only durable | Soft | No | N/A |

Checklist:

- [ ] Confirm Fasal publish attributes vs Pub/Sub gateway mapping ([FASAL_PUBSUB_GATEWAY.md](FASAL_PUBSUB_GATEWAY.md))
- [ ] Policies created for the 2–3 types (console or API)
- [ ] Accept smoke with real payload shape (correlation IDs recorded)
- [ ] Gateway: `GATEWAY_AUTH_TOKEN` + network policy if leaving open LAN PoV

---

## Week 2 — FasalJet staging + soil/flow verify

Follow [FASALJET_WEEK2.md](FASALJET_WEEK2.md).

```bash
export FASALJET_MODE=live
export FASALJET_API_BASE_URL=https://…   # customer staging
export FASALJET_API_KEY=…                # customer-owned
cd examples/fasaljet-adapter && go run .

# Relay
export RELAY_ACTION_TARGETS=farm-controller=http://127.0.0.1:8091/v1/actions
export RELAY_VERIFY_PROBE_URL=https://telemetry…/zones/…
```

Checklist:

- [ ] `FASALJET_MODE=live` against **staging** (not production farm without sponsor)
- [ ] Duplicate `Idempotency-Key` does not double-actuate
- [ ] `RELAY_VERIFY_PROBE_URL` (or per-event `data.verification_probe`) returns real evidence
- [ ] No `mock://` in `RELAY_ACTION_TARGETS`
- [ ] `./scripts/check-prod-config.sh` can pass once auth/TLS are also set (Week 3)

---

## Week 3 — OIDC, DLQ runbook, reliability evidence

1. **Auth / TLS** — fill [config/customer.env.example](../config/customer.env.example); `RELAY_DEMO=false`; real certs  
2. **Gate** — `./scripts/customer-ready.sh --env-file …`  
3. **DLQ drill** — [runbooks/DLQ.md](runbooks/DLQ.md)  
4. **Evidence** — copy [RELIABILITY_EVIDENCE_TEMPLATE.md](RELIABILITY_EVIDENCE_TEMPLATE.md) for the pilot farm; run `scripts/chaos-evidence.sh`; fill E1–E7  
5. **Ops** — real notify channels; load [k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml); Postgres backup drill  

Only after Week 3 exit criteria: language may move from **PoV** to **single-farm pilot (production config)**.

---

## Out of week scope

- Contractual SLAs · AgentOps · multi-AZ HA Postgres as default edge claim  
- Live production FasalJet credentials in this repo (customer-side only)

Related: [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · [ACTION_GATEWAY_CONTRACT.md](ACTION_GATEWAY_CONTRACT.md)
