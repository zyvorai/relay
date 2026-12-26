# Settings

## Purpose

Per-tenant and process config — act/notify/verify/OIDC/JWT live; storage/TLS/listen/workers/demo need restart.

## When to use it

- Operate **Settings** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `settings`
- Nav: **Subnav → Settings (admin)**

## Operate from the console (UX)

1. Open **Settings** (admin only).
2. Edit Act targets, notify, verify probe, OIDC, JWT, relay-edge base URL as needed.
3. **Save changes** — toast notes if a process restart is required.
4. After Revati restart, re-login and re-sync JWT to pubsub/edge.
5. **Empty / fail:** Admin only empty state → elevate role; save rejected → validation / auth.
6. **Success:** Toast Saved; Act reaches pubsub `/v1/actions` on next Approve.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Providers](../console/providers.md)
- [Categories](../console/categories.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
