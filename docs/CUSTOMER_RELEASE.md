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
- [x] Operator console + OpenAPI  

## Production Ready (required before “customer release”)

| Gate | How |
|------|-----|
| `RELAY_DEMO=false` + strong JWT | `scripts/check-prod-config.sh` |
| TLS / Ingress | [k8s/ingress-tls.example.yaml](../k8s/ingress-tls.example.yaml) |
| OIDC IdP configured | Env vars in [DEPLOYMENT.md](DEPLOYMENT.md); fixture smoke in auth tests |
| Verification from telemetry | `RELAY_VERIFY_PROBE_URL` **required** for prod profile (`check-prod-config.sh`) |
| Controller adapter | Point `RELAY_ACTION_TARGETS` at customer FasalJet/API or [examples/fasaljet-adapter](../examples/fasaljet-adapter) stub for staging |
| Paging upstream | [examples/alertmanager-webhook](../examples/alertmanager-webhook) |
| Prometheus alerts | [k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml) (incl. notify backlog) |
| Chaos evidence E1–E7 + DLQ | [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) · `scripts/chaos-evidence.sh` |
| HA Postgres / PVC backup | Still a hardening gate — single PVC is PoV-class; drill helper `scripts/postgres-pvc-backup-example.sh` |

Notify volume tuning: [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume) · `scripts/notify-flood.sh`.  
Vs open-source glue: [COMPARISON.md](COMPARISON.md). Brand: [brand/](brand/).

## Explicitly out of release claim

- Contractual 99.99% availability  
- Live FasalJet production credentials (customer-owned Week-2 integration)  
- Multi-AZ Patroni / HA Postgres as default  
- Full OIDC browser redirect in the Expo console (API token exchange only)

Related: [PRODUCT_CHECKLIST.md](PRODUCT_CHECKLIST.md) · [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md)
