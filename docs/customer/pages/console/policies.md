# Policies

## Purpose

Admin-editable reliability contracts — match, channels, ACK, escalation, approval, verify.

## When to use it

- Operate **Policies** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `policies`
- Nav: **Subnav → Policies**

## Operate from the console (UX)

1. Open **Policies**.
2. **+ New policy** or **Edit** an existing card.
3. Set event types, initial channels, ACK timeout, escalation, require approval, verify rules → **Save policy**.
4. **Enable** / **Disable** without deleting.
5. **Empty / fail:** No policies → Onboarding or Categories Apply first.
6. **Success:** Policy card shows 01… steps; matching events follow the contract.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Categories](categories.md)
- [Simulator](simulator.md)
- [Events](events.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
