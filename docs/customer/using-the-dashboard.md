# Using the Dashboard

The console is a reliability command center embedded in Revati (`https://<host>:<port>/`).

## Shell chrome

| Region | What it does |
|--------|----------------|
| Sidebar | Brand, tenant, NAVIGATE, CONTROL LOOP stages, ATTENTION, LIVE footer; collapse with `[` / `]` |
| TopBar | ⌘K / Ctrl+K search, theme (dark/light), account |
| Subnav | Overview · Events · DLQ · Categories · Policies · Providers · Simulator (+ Settings · Onboarding if admin) |
| Superadmin | **Tenants only** — no tenant-scoped screens |

## Control loop (always visible)

Accept → Notify → Ack → Act → Verify — every event card shows the five-stage rail. Product lines: never lose an accepted event; never knowingly execute a critical action twice; never call an action successful until verified.

## Operate tips

1. Start on **Overview** — attention chips jump to Events/DLQ.
2. Prove the loop with **Simulator** before wiring production publishers.
3. Admins: **Categories → Apply** or **Onboarding** before expecting matches.
4. After every Revati restart, re-login and **re-sync** JWT to pubsub and edge.
5. Never paste lab IPs into runbooks — use `<host>`.

## Related

- [Getting Started](getting-started.md)
- [Page index](PAGE_INDEX.md)
- [Workflows](workflows.md)
