# UX configuration — all knobs

Admin **Settings** (`/settings`, `GET/PUT /v1/settings`) edits the full Relay config document — **per tenant** since the multi-tenancy work ([MULTI_TENANCY.md](MULTI_TENANCY.md)): each tenant has its own action targets, notify wiring, verify probe, and Forge config, fully isolated from every other tenant on the same process. Every `PUT /v1/settings` is recorded in the admin audit trail ([SECURITY.md](SECURITY.md)).

| Area | UX | Apply |
|------|-----|--------|
| Demo mode / demo user+password | Settings | Live, **per tenant** (each tenant's own demo login); mock vs real notify providers need restart |
| JWT secret | Settings (write-only) | Live (invalidates old tokens) — **process-wide**, not per-tenant (one signing secret for the whole process) |
| Public base URL | Settings | Live — **process-wide** |
| OIDC issuer/client/secret/redirect/scopes/groups | Settings | Live (`OIDC.Reconfigure`) — **process-wide by design**, one IdP per process (see [MULTI_TENANCY.md](MULTI_TENANCY.md)) |
| Action targets + verify probe | Settings | Live, **per tenant** |
| SMTP / SMS / WhatsApp / Slack / Teams / Ntfy | Settings | Live, **per tenant**, when real providers wired (lab: Mailpit + `lab-notify-deploy.sh`) |
| FCM project/tokens | Settings | Live — **process-wide**, not per-tenant (one Firebase project per deployment is the normal shape) |
| Forge URL + API key | Settings | Live, **per tenant** |
| Storage + DATABASE_URL | Settings | **Restart** |
| TLS cert/key paths + listen addr | Settings | **Restart** |
| Worker pools / interval / batch | Settings | **Restart** |
| GCP project / Pub/Sub topic | Settings | **Restart** (publisher built at boot) |
| Policies (incl. escalations, decision backend, TTL, max attempts) | Policies screen | Live |
| Scenarios | Simulator | Live |

First boot still needs enough env to start the process (`DATABASE_URL` if postgres, or memory). After that, admins own config in UX.

Lab FCM stub (not customer production): set process env `FCM_BASE_URL` + `GOOGLE_TOKEN_URL` to the catcher — see [DEPLOYMENT.md](DEPLOYMENT.md#live-notify-demofalse).

Remaining **site** work (not missing UX fields): real IdP/certs/Jet endpoints, chaos evidence — [GAPS.md](GAPS.md) / [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md).
