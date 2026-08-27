# Customer release readiness — Zyvor Relay

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

Honest posture for sales and engineering. This is **not** a contractual SLO.

| Posture | Status | Meaning |
|---------|--------|---------|
| **PoV Ready** | **Yes** | Edge VM / k3s demo with mock notify, mock or stub controller, demo login; L0–L11 green on lab |
| **Production Ready** | **No** (until checklist below) | Real telemetry verify, TLS, non-demo auth, filled chaos evidence, customer controller adapter |

## PoV Ready (ship today)

- [x] Accept → Notify → Ack → Act → Verify control loop  
- [x] Postgres or memory store · outbox / inbox · DLQ  
- [x] Multi-queue async notify workers (per-channel jobs; scale via `RELAY_NOTIFY_WORKERS`)  
- [x] Action Gateway Idempotency-Key  
- [x] Native + optional Forge decision backends  
- [x] `deploy-remote` / `deploy-edge-k8s` · Fasal scenario matrix  
- [x] Operator console + OpenAPI — palette in [UX.md](UX.md)  

## Production Ready (required before “customer release”)

**Actionable checklist:** [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) · env template: [config/customer.env.example](../config/customer.env.example) · gate: `scripts/customer-ready.sh`

| Gate | How |
|------|-----|
| `RELAY_DEMO=false` + strong JWT | `scripts/check-prod-config.sh` |
| TLS / Ingress | [k8s/ingress-tls.example.yaml](../k8s/ingress-tls.example.yaml) |
| OIDC + RBAC | `RELAY_OIDC_*` **required** by prod gate; groups for admin/operator; [DEPLOYMENT.md](DEPLOYMENT.md) |
| Verification from telemetry | `RELAY_VERIFY_PROBE_URL` **required** for prod profile (`check-prod-config.sh`) |
| Controller adapter | Point `RELAY_ACTION_TARGETS` at customer FasalJet/API or [examples/fasaljet-adapter](../examples/fasaljet-adapter) with `FASALJET_MODE=live` |
| Paging upstream | [examples/alertmanager-webhook](../examples/alertmanager-webhook) |
| Prometheus alerts | [k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml) (incl. notify backlog) |
| Chaos evidence E1–E7 + DLQ | Blank: [RELIABILITY_EVIDENCE_TEMPLATE.md](RELIABILITY_EVIDENCE_TEMPLATE.md) · lab ref: [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) · `scripts/chaos-evidence.sh` · [runbooks/DLQ.md](runbooks/DLQ.md) |
| HA Postgres / PVC backup | Optional [k8s/ha/](../k8s/ha/); default edge stays single PVC · drill `scripts/postgres-pvc-backup-example.sh` · optional Atlas: [ATLAS_STORAGE.md](ATLAS_STORAGE.md) |
| Operational SLIs | [OPERATIONAL_SLO.md](OPERATIONAL_SLO.md) — ops targets only, **not** contractual |

Notify volume tuning: [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume) · `scripts/notify-flood.sh`.  
Vs open-source glue: [COMPARISON.md](COMPARISON.md). Brand: [brand/](brand/).

## Explicitly out of release claim

- **Contractual** 99.99% (or any MSA-backed) availability — see [OPERATIONAL_SLO.md](OPERATIONAL_SLO.md) for non-contractual ops targets  
- Live FasalJet **customer credentials** (adapter supports `FASALJET_MODE=live`; Week-2: [FASALJET_WEEK2.md](FASALJET_WEEK2.md))  
- Multi-AZ Patroni / HA Postgres as **default** edge deploy (example only under [k8s/ha/](../k8s/ha/))  
- AgentOps POC — not part of Relay customer deploy readiness  

OIDC browser redirect + PKCE is supported in the Expo web console when `RELAY_OIDC_REDIRECT_URI` is set; native still uses paste-token exchange.

**Fasal weeks:** [FASAL_PILOT_WEEKS.md](FASAL_PILOT_WEEKS.md)

Related: [PRODUCT_CHECKLIST.md](PRODUCT_CHECKLIST.md) · [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) · [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md)
