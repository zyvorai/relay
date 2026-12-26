# Tenants

## Purpose

Superadmin-only tenant registry — create, edit, purge, delete isolated tenants.

## When to use it

- Operate **Tenants** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `tenants`
- Nav: **Subnav → Tenants (superadmin session only)**

## Operate from the console (UX)

1. Sign in as superadmin (tenant-scoped screens hide).
2. **+ New tenant** → Create tenant (optional template).
3. **Edit** / **Purge data** / **Delete** (confirm — destructive).
4. Sign in as a tenant admin to operate that estate.
5. **Empty / fail:** No tenants → create one; Delete blocked if still in use by mistake.
6. **Success:** Tenant listed; tenant login sees isolated policies/events.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Login](../auth/login.md)
- [Onboarding](../admin/onboarding.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
