# UX configuration — all knobs

Admin **Settings** (`/settings`, `GET/PUT /v1/settings`) edits the full Relay config document.

| Area | UX | Apply |
|------|-----|--------|
| Demo mode / demo user+password | Settings | JWT/demo login live; **mock vs real notify providers need restart** |
| JWT secret | Settings (write-only) | Live (invalidates old tokens) |
| Public base URL | Settings | Live |
| OIDC issuer/client/secret/redirect/scopes/groups | Settings | Live (`OIDC.Reconfigure`) |
| Action targets + verify probe | Settings | Live |
| SMTP / SMS / WhatsApp / Slack / Teams / Ntfy / FCM | Settings | Live when real providers wired (lab: Mailpit + `lab-notify-deploy.sh`) |
| Forge URL + API key | Settings | Live |
| Storage + DATABASE_URL | Settings | **Restart** |
| TLS cert/key paths + listen addr | Settings | **Restart** |
| Worker pools / interval / batch | Settings | **Restart** |
| GCP project / Pub/Sub topic | Settings | **Restart** (publisher built at boot) |
| Policies (incl. escalations, decision backend, TTL, max attempts) | Policies screen | Live |
| Scenarios | Simulator | Live |

First boot still needs enough env to start the process (`DATABASE_URL` if postgres, or memory). After that, admins own config in UX.

Lab FCM stub (not customer production): set process env `FCM_BASE_URL` + `GOOGLE_TOKEN_URL` to the catcher — see [DEPLOYMENT.md](DEPLOYMENT.md#live-notify-demofalse).

Remaining **site** work (not missing UX fields): real IdP/certs/Jet endpoints, chaos evidence — [GAPS.md](GAPS.md) / [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md).
