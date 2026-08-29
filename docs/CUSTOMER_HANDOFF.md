# Customer handoff — remote-only (no Zyvor site visit)

**Goal:** Customer / partner ops configures production Relay entirely over HTTPS console + their own IdP/certs/adapters. Zyvor does not need to travel for config.

## What ships complete in this repo

| Capability | Where |
|------------|--------|
| Full config UX | Admin **Settings** — [UX_SETTINGS.md](UX_SETTINGS.md) |
| Multi-tenant registry (add/modify/purge/delete) + isolated dispatch | Superadmin **Tenants** screen — [MULTI_TENANCY.md](MULTI_TENANCY.md) |
| Policies + escalations | Policies screen |
| Scenarios / DLQ / control loop | Console |
| Prod config gate | `scripts/check-prod-config.sh` · `scripts/customer-ready.sh` |
| Export Settings → env | `GET /v1/settings/env` · `scripts/export-settings-env.sh` |
| OIDC-aware lab scripts | `scripts/lib/auth.sh` · `scripts/lab-prod-all.sh` |
| Lab live notify stack | `scripts/lab-notify-deploy.sh` (Mailpit + SMS/FCM catcher) |
| FasalJet adapter | `examples/fasaljet-adapter` + [FASALJET_WEEK2.md](FASALJET_WEEK2.md) |
| Atlas PVC/backup (optional) | [ATLAS_STORAGE.md](ATLAS_STORAGE.md) |
| Evidence blank | [RELIABILITY_EVIDENCE_TEMPLATE.md](RELIABILITY_EVIDENCE_TEMPLATE.md) |
| DLQ runbook | [runbooks/DLQ.md](runbooks/DLQ.md) |
| Pilot weeks | [FASAL_PILOT_WEEKS.md](FASAL_PILOT_WEEKS.md) |

## Remote sequence (customer performs)

```text
1. Edge/k3s/VM install (their IT) — postgres + TLS cert from their CA
2. Apply migrations 001–009
3. Boot Relay with bootstrap env (enough to open console once)
   — set RELAY_SUPERADMIN_USER/PASSWORD if they'll manage more than one tenant on this process (optional)
4. Admin logs in (demo once, then Settings → OIDC + demo=false → restart if needed)
5. Settings: action targets, verify probe, notify (real SMTP/SMS/FCM), JWT
6. Export: ./scripts/export-settings-env.sh → check-prod-config.sh
7. FasalJet/API credentials (customer-owned) → adapter live mode
8. Chaos evidence + backup drill on their schedule
9. Sign evidence sheet — Customer Production Ready for that site
```

## What Zyvor still cannot do from a laptop

These require **customer-owned** secrets / network / IdP — not missing product code:

- Their OIDC client registration + group names  
- Their TLS certificates (real CA)  
- Their FasalJet / farm API keys  
- Their SMTP/SMS/FCM vendor accounts  
- Running chaos on their edge and signing the evidence sheet  

Hand them [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) + this doc. Engineering travel is optional support, not a blocker.

## Verify package before handoff

```bash
./scripts/customer-ready.sh --env-file config/customer.env.example  # expect FAIL until filled
go test ./internal/...
# rebuild embedded console after UI changes:
./scripts/build-webui.sh
# Zyvor reference lab (OIDC + notify):
./scripts/lab-prod-all.sh
# optional browser regression (Chrome required):
RELAY_TLS_INSECURE=1 BASE=https://YOUR_HOST:18080 ./scripts/chrome-ui-test.sh
```
