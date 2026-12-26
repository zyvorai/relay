# DLQ

## Purpose

Dead-lettered jobs past max attempts — replay or resolve before the loop recovers.

## When to use it

- Operate **DLQ** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `dlq`
- Nav: **Subnav → DLQ · Overview attention · sidebar ATTENTION**

## Operate from the console (UX)

1. Open **DLQ** (or jump from attention chip).
2. **Refresh** the list.
3. **Replay** to retry; **Resolve** drops without retry (confirm).
4. **Empty / fail:** DLQ empty is healthy; replay fails → fix action target / policy then retry.
5. **Success:** Job leaves DLQ; related event progresses or is closed deliberately.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Events](events.md)
- [Settings](../admin/settings.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
