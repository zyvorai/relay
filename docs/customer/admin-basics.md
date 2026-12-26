# Admin basics

## Ports & listen

| Topic | Detail |
|-------|--------|
| Listen | `REVATI_ADDR` / `REVATI_PORT` — commonly `:8443` or `:18080` with TLS cert/key |
| Console | Same origin as API — embedded `webui` at `/` |
| Health | `GET /healthz` (and product health in the header) |

Document hosts as `<host>` only.

## Auth

| Topic | Detail |
|-------|--------|
| Demo | `REVATI_DEMO=true`, `REVATI_DEMO_USER` / `REVATI_DEMO_PASSWORD` |
| JWT | `REVATI_JWT_SECRET`; share login token with pubsub and edge as `REVATI_AUTH_TOKEN` |
| OIDC | Configure IdP; console shows SSO when enabled |
| Roles | Operator · admin (Settings/Onboarding) · superadmin (Tenants) |

## Act / notify / verify

| Topic | Detail |
|-------|--------|
| Act targets | `REVATI_ACTION_TARGETS=…=https://<pubsub-host>:8081/v1/actions,…` or **Settings** |
| TLS outbound | `REVATI_TLS_INSECURE=1` for self-signed Action Gateway HTTPS |
| Forge (optional) | `REVATI_FORGE_BASE_URL`, `REVATI_FORGE_API_KEY` — leave unset for native decisions |
| Storage | `REVATI_STORAGE=memory` (lab) or Postgres |
| relay-edge URL | Settings → used by Categories → Apply seeding |

## Operate from the console (admin)

1. **Settings → Save** for live act/notify/verify/OIDC/JWT changes.
2. Restart Revati only when toast says storage/TLS/listen/workers/demo need it — then re-sync tokens.
3. **Tenants** (superadmin) to provision isolated estates; **Onboarding** / **Categories** per tenant.
4. Watch **Providers** and **DLQ** after notify/act changes.

## Related

- [Getting Started](getting-started.md)
- [Settings](pages/admin/settings.md)
- [Tenants](pages/superadmin/tenants.md)
