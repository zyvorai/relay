# Admin basics

## Ports & listen

| Topic | Detail |
|-------|--------|
| Listen | `RELAY_ADDR` / `RELAY_PORT` — commonly `:8443` or `:18080` with TLS cert/key |
| Console | Same origin as API — embedded `webui` at `/` |
| Health | `GET /healthz` (and product health in the header) |

Document hosts as `<host>` only.

## Auth

| Topic | Detail |
|-------|--------|
| Demo | `RELAY_DEMO=true`, `RELAY_DEMO_USER` / `RELAY_DEMO_PASSWORD` |
| JWT | `RELAY_JWT_SECRET`; share login token with pubsub and edge as `RELAY_AUTH_TOKEN` |
| OIDC | Configure IdP; console shows SSO when enabled |
| Roles | Operator · admin (Settings/Onboarding) · superadmin (Tenants) |

## Act / notify / verify

| Topic | Detail |
|-------|--------|
| Act targets | `RELAY_ACTION_TARGETS=…=https://<pubsub-host>:8081/v1/actions,…` or **Settings** |
| TLS outbound | `RELAY_TLS_INSECURE=1` for self-signed Action Gateway HTTPS |
| Forge (optional) | `RELAY_FORGE_BASE_URL`, `RELAY_FORGE_API_KEY` — leave unset for native decisions |
| Storage | `RELAY_STORAGE=memory` (lab) or Postgres |
| relay-edge URL | Settings → used by Categories → Apply seeding |

## Operate from the console (admin)

1. **Settings → Save** for live act/notify/verify/OIDC/JWT changes.
2. Restart Relay only when toast says storage/TLS/listen/workers/demo need it — then re-sync tokens.
3. **Tenants** (superadmin) to provision isolated estates; **Onboarding** / **Categories** per tenant.
4. Watch **Providers** and **DLQ** after notify/act changes.

## Related

- [Getting Started](getting-started.md)
- [Settings](pages/admin/settings.md)
- [Tenants](pages/superadmin/tenants.md)
