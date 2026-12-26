# Onboarding

## Purpose

Admin-only first-run — define event types and reliability contract when a tenant has no policies/scenarios.

## When to use it

- Operate **Onboarding** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `onboarding`
- Nav: **Subnav → Onboarding (auto when empty tenant)**

## Operate from the console (UX)

1. Land here automatically when the tenant has no policies/scenarios, or open **Onboarding**.
2. Create first policy (or **Go to Categories** to Apply a template).
3. Add a sample Simulator scenario.
4. Return to Overview and run simulate.
5. **Empty / fail:** Save blocked → fill required event types; non-admin cannot complete.
6. **Success:** Policies + scenario exist; Overview simulate works.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Categories](../console/categories.md)
- [Policies](../console/policies.md)
- [Simulator](../console/simulator.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
