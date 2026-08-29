# Customer deployment checklist — Zyvor Relay

**Posture:** PoV Ready **Yes** · Lab Production Posture **Yes** (Zyvor `212` lab) · Customer Production Ready **No** until every **P0** below is green **on the customer site**.

**Remote handoff:** Zyvor does not need an on-site visit for Relay configuration — admins use console **Settings**.  
Guide: [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md) · Full UX knobs: [UX_SETTINGS.md](UX_SETTINGS.md) · Honesty: [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md)

This is the actionable path from [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md).  
Do **not** tell a customer the product is production-deployed until P0 is complete and evidence is signed **on their edge**.

## Minimum pilot sequence

```text
PoV lab green
  → OIDC + TLS + prod config gate
  → live Action Gateway / FasalJet adapter
  → telemetry verify probe
  → real notify channels
  → chaos evidence E1–E7 + Postgres backup drill
  → single-farm pilot
```

Zyvor reference lab (already green):

```bash
./scripts/lab-notify-deploy.sh    # Mailpit + SMS/FCM catcher
./scripts/lab-prod-all.sh         # PASS=10 FAIL=0 target
# template: config/lab-fasal-demo.env.example
```

Gate script for a **customer** env (fail closed):

```bash
# Fill config/customer.env.example → /etc/zyvor-relay/customer.env
./scripts/check-prod-config.sh --env-file /etc/zyvor-relay/customer.env
./scripts/customer-ready.sh --env-file /etc/zyvor-relay/customer.env
```

---

## P0 — must have before customer edge

### 1. Non-demo auth

- [ ] `RELAY_DEMO=false`
- [ ] `RELAY_JWT_SECRET` ≥ 24 chars, not a default
- [ ] `./scripts/check-prod-config.sh` passes

Token revocation (logout invalidates immediately) and rate limiting (login/event-ingestion/tenant-creation) ship on by default with sane limits — no config required; see [SECURITY.md](SECURITY.md) if you need to tune `RELAY_LOGIN_RATE_LIMIT`/`RELAY_EVENT_RATE_LIMIT`.

### 2. OIDC + RBAC

- [ ] `RELAY_OIDC_ISSUER` + `RELAY_OIDC_CLIENT_ID` set
- [ ] `RELAY_OIDC_REDIRECT_URI` matches console URL (HTTPS)
- [ ] `RELAY_OIDC_ADMIN_GROUPS` / `RELAY_OIDC_OPERATOR_GROUPS` mapped to IdP groups
- [ ] Operator can approve; admin can manage policies/simulator (see `backend/internal/auth`)

### 3. TLS / Ingress

- [ ] `RELAY_PUBLIC_BASE_URL=https://…` (real hostname)
- [ ] Real certs: binary `RELAY_TLS_CERT`/`RELAY_TLS_KEY` **or** [k8s/ingress-tls.example.yaml](../k8s/ingress-tls.example.yaml) + cert-manager
- [ ] No reliance on self-signed lab certs for customer operators

### 4. Postgres

- [ ] `RELAY_STORAGE=postgres` + `DATABASE_URL` (sslmode as required by site)
- [ ] Migrations applied (`backend/migrations/`)
- [ ] `/readyz` fails closed when DB down

### 5. Telemetry verification

- [ ] `RELAY_VERIFY_PROBE_URL` set (prod gate / **Settings → Verify**) 
- [ ] Critical events carry `data.verification_probe` when site-specific
- [ ] Delay-only auto-verify **disabled** for customer claim (no demo delay)

### 6. Live controller adapter

- [ ] Action targets have **no** `mock://` (env or **Settings → Act**)
- [ ] Points at Action Gateway or [examples/fasaljet-adapter](../examples/fasaljet-adapter) with `FASALJET_MODE=live`
- [ ] Duplicate `Idempotency-Key` does not double-actuate (staging smoke)
- [ ] Follow [FASALJET_WEEK2.md](FASALJET_WEEK2.md) for credentials (customer-owned)

### 7. Console Settings (admin)

- [ ] Migration `006_settings.sql` applied
- [ ] Admin can open **Settings** and save act/notify/verify without redeploy
- [ ] Remaining gaps: [GAPS.md](GAPS.md)

---

## P1 — ops hardening (before wider rollout)

### Real notify

- [ ] SMTP and/or SMS/WhatsApp/FCM/Slack configured (Settings or env — not mocks)
- [ ] Escalation path tested (ACK timeout → next channel)

### Observability

- [ ] Prometheus scrapes `/metrics`
- [ ] [k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml) loaded (notify backlog, etc.)
- [ ] On-call knows how to read `relay_jobs_pending`

### Reliability evidence

- [ ] Copy [RELIABILITY_EVIDENCE_TEMPLATE.md](RELIABILITY_EVIDENCE_TEMPLATE.md) → site evidence sheet
- [ ] Run `RELAY_TLS_INSECURE=0 BASE=https://… ./scripts/chaos-evidence.sh` (or with valid CA)
- [ ] E1–E7 marked Pass with correlation IDs
- [ ] DLQ inspect / replay exercised
- [ ] Sign-off table filled

### Postgres backup

- [ ] Drill [scripts/postgres-pvc-backup-example.sh](../scripts/postgres-pvc-backup-example.sh) (or site backup tool)
- [ ] Optional Atlas volume protection: [ATLAS_STORAGE.md](ATLAS_STORAGE.md) · `scripts/atlas-provision-relay-storage.sh` · `--atlas` backup
- [ ] Document RPO/RTO for that farm/region

---

## P2 — as needed

- [ ] Alertmanager → Relay Accept ([examples/alertmanager-webhook](../examples/alertmanager-webhook))
- [ ] HA Postgres only if customer requires it ([k8s/ha/](../k8s/ha/)) — not default edge claim
- [ ] Pub/Sub gateway: `GATEWAY_AUTH_TOKEN` + network policy (not open LAN)

---

## Explicitly do **not** sell as done

- Contractual 99.99% / MSA SLAs — [OPERATIONAL_SLO.md](OPERATIONAL_SLO.md) is ops-only
- Live FasalJet **customer** credentials (adapter ships; keys are theirs)
- Multi-AZ Patroni as the **default** edge package
- AgentOps POC — out of Relay customer deploy scope

---

## Fasal.co pilot weeks

See [FASAL_PILOT_WEEKS.md](FASAL_PILOT_WEEKS.md):

| Week | Outcome |
|------|---------|
| 0 | PoV lab (done) |
| 1 | Map 2–3 live event types |
| 2 | FasalJet staging + soil/flow verify |
| 3 | OIDC, DLQ runbook, evidence for one farm |

---

## Related

| Doc | Role |
|-----|------|
| [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) | PoV vs Production posture |
| [config/customer.env.example](../config/customer.env.example) | Production env template |
| [scripts/check-prod-config.sh](../scripts/check-prod-config.sh) | Fail-closed gate |
| [scripts/customer-ready.sh](../scripts/customer-ready.sh) | Gate + remaining checklist printout |
| [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) | Domain integration |
| [runbooks/DLQ.md](runbooks/DLQ.md) | Operator DLQ procedure |
| [ATLAS_STORAGE.md](ATLAS_STORAGE.md) | Optional Atlas PVC + volume backups for Postgres |
