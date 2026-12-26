# Simulator

## Purpose

Admin-editable scenario library and manual Accept — prove the loop without waiting for production traffic.

## When to use it

- Operate **Simulator** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `simulator`
- Nav: **Subnav → Simulator**

## Operate from the console (UX)

1. Open **Simulator**.
2. Admin: **+ New scenario** → Save; **Run scenario** on a card; Delete with confirm.
3. Or **Accept a custom event** (same durable path as Pub/Sub push, with idempotency).
4. Watch Overview / Events for Accept → … → Verify.
5. **Empty / fail:** No scenarios → Onboarding or admin add; Ask admin if non-admin.
6. **Success:** New event in ledger with advancing stage rail.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Events](events.md)
- [Overview](dashboard.md)
- [Onboarding](../admin/onboarding.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
