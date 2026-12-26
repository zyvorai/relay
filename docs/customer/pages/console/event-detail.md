# Event detail

## Purpose

Operator decisions, deliveries, actions, verification evidence, and immutable forensic timeline for one event.

## When to use it

- Operate **Event detail** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `event-detail`
- Nav: **Events → open a card**

## Operate from the console (UX)

1. Open an event from the ledger.
2. **Acknowledge** when ACK is required.
3. Critical path: **Approve & execute** or **Reject** (confirm); or **Execute recommended action** when shown.
4. Read Forensic trail + Evidence panels.
5. **← Back to events** when done.
6. **Empty / fail:** No event selected → pick one from Events; Act fails → check Settings act targets / pubsub reachability.
7. **Success:** State advances toward verified; action evidence recorded.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Events](events.md)
- [Policies](policies.md)
- [Settings](../admin/settings.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
