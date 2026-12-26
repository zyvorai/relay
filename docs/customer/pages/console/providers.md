# Providers

## Purpose

Notification / bus dependency health — replaceable providers separate from ACK and verified action state.

## When to use it

- Operate **Providers** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `providers`
- Nav: **Subnav → Providers**

## Operate from the console (UX)

1. Open **Providers** after dashboard refresh.
2. Confirm expected channels (on-prem mocks, webhooks, optional cloud) show healthy.
3. Investigate amber/red before blaming the control loop.
4. **Empty / fail:** No providers reported → wait for dashboard refresh / check notify config in Settings.
5. **Success:** Provider health matches Overview delivery strip.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Overview](dashboard.md)
- [Settings](../admin/settings.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
