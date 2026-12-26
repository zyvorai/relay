# Events

## Purpose

Filterable event ledger with five-stage rail (Accept → Notify → Ack → Act → Verify) on every card.

## When to use it

- Operate **Events** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `events`
- Nav: **Subnav → Events · ⌘K → Attention / Failed**

## Operate from the console (UX)

1. Open **Events**; confirm live stream vs polling in the subtitle.
2. Filter via control-loop stages or attention / failed command-palette jumps.
3. Open a card → Event detail for decisions and timeline.
4. **Empty / fail:** Nothing in this view → clear filters or Accept via Simulator / pubsub / edge.
5. **Success:** Cards show stage progress; attention counts match Overview.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Event detail](event-detail.md)
- [Overview](dashboard.md)
- [DLQ](dlq.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
