# Customer release readiness — Zyvor Relay

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

Honest posture for sales and engineering. This is **not** a contractual SLO.

| Posture | Status | Meaning |
|---------|--------|---------|
| **PoV Ready** | **Yes** | Edge VM / k3s demo with mock notify, stub controller, demo login; L0–L13 green |
| **Lab Production Posture** | **Yes** (reference lab `<ephemeral-ip>`) | `RELAY_DEMO=false`, OIDC, Postgres, live action gateway + verify probe, live notify path (Mailpit + SMS/FCM catcher), chaos E1–E7, `lab-prod-all` **PASS=10** — [TEST_RESULTS.md](../TEST_RESULTS.md) |
| **Customer Production Ready** | **No** (until site checklist) | Real CA TLS, customer FasalJet/API creds, real Firebase/SMS/SMTP vendors, evidence signed on **their** edge |

## PoV Ready (ship today)

- [x] Accept → Notify → Ack → Act → Verify control loop  
- [x] Postgres or memory store · outbox / inbox · DLQ  
- [x] Multi-queue async notify workers (per-channel jobs; scale via `RELAY_NOTIFY_WORKERS`)  
- [x] Action Gateway Idempotency-Key  
- [x] Native + optional Forge decision backends  
- [x] `deploy-remote` / `deploy-edge-k8s` · Fasal scenario matrix  
- [x] Operator console + OpenAPI — palette in [UX.md](UX.md)  
- [x] L13 Chrome UI + Settings export / prod gate scripts  

## Lab Production Posture (Zyvor reference lab)

Verified on `operator@<ephemeral-ip>` — orchestrator: `./scripts/lab-prod-all.sh`

| Gate | Lab status |
|------|------------|
| `RELAY_DEMO=false` + strong JWT | Done |
| OIDC + RBAC (Keycloak `relay-chrome`) | Done — issuer `http://auth.<ephemeral-ip>.nip.io:30591/realms/relay-chrome` |
| Postgres + migration `006_settings` | Done (`:15432`) |
| Live action target + verify probe | Done (`:18083` fasal-pubsub-gateway) |
| Notify fcm → sms → email | Done — Mailpit `:1025`/`:18025` + catcher `:18084` (`scripts/lab-notify-deploy.sh`) |
| Chaos E1–E7 + DLQ + pg_dump drill | Done — [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) |
| TLS | Self-signed only (lab) |

```bash
./scripts/lab-notify-deploy.sh
./scripts/lab-prod-all.sh
# env template: config/lab-fasal-demo.env.example
```

## Customer Production Ready (required before “customer release”)

**Actionable checklist:** [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) · env template: [config/customer.env.example](../config/customer.env.example) · gate: `scripts/customer-ready.sh` · remote handoff: [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md)

| Gate | How |
|------|-----|
| `RELAY_DEMO=false` + strong JWT | `scripts/check-prod-config.sh` |
| Trusted CA TLS / Ingress | [k8s/ingress-tls.example.yaml](../k8s/ingress-tls.example.yaml) — not self-signed |
| OIDC + RBAC | Customer IdP · `RELAY_OIDC_*` · [DEPLOYMENT.md](DEPLOYMENT.md) |
| Verification from telemetry | Customer `RELAY_VERIFY_PROBE_URL` |
| Controller adapter | Customer FasalJet/API or [examples/fasaljet-adapter](../examples/fasaljet-adapter) `FASALJET_MODE=live` |
| Real notify vendors | Customer SMTP/SMS/FCM (lab uses stubs; set `FCM_BASE_URL` only for lab) |
| Paging upstream | [examples/alertmanager-webhook](../examples/alertmanager-webhook) |
| Prometheus alerts | [k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml) |
| Chaos evidence E1–E7 on **customer** edge | [RELIABILITY_EVIDENCE_TEMPLATE.md](RELIABILITY_EVIDENCE_TEMPLATE.md) · `scripts/chaos-evidence.sh` |
| HA Postgres / PVC backup | Optional [k8s/ha/](../k8s/ha/); drill `scripts/postgres-pvc-backup-example.sh` · [ATLAS_STORAGE.md](ATLAS_STORAGE.md) |
| Operational SLIs | [OPERATIONAL_SLO.md](OPERATIONAL_SLO.md) — ops targets only, **not** contractual |

Notify volume tuning: [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume) · `scripts/notify-flood.sh`.  
Vs open-source glue: [COMPARISON.md](COMPARISON.md). Brand: [brand/](brand/).

## Explicitly out of release claim

- **Contractual** 99.99% (or any MSA-backed) availability — see [OPERATIONAL_SLO.md](OPERATIONAL_SLO.md)  
- Live FasalJet **customer credentials** (adapter supports `FASALJET_MODE=live`; Week-2: [FASALJET_WEEK2.md](FASALJET_WEEK2.md))  
- Multi-AZ Patroni / HA Postgres as **default** edge deploy (example only under [k8s/ha/](../k8s/ha/))  
- AgentOps POC — not part of Relay customer deploy readiness  

OIDC browser redirect + PKCE is supported in the Expo web console when `RELAY_OIDC_REDIRECT_URI` is set; native still uses paste-token exchange.

**Fasal weeks:** [FASAL_PILOT_WEEKS.md](FASAL_PILOT_WEEKS.md)

Related: [PRODUCT_CHECKLIST.md](PRODUCT_CHECKLIST.md) · [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) · [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) · [TEST_RESULTS.md](../TEST_RESULTS.md)
