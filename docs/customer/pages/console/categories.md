# Categories

## Purpose

Generic onboarding templates — Apply creates policy + action target (+ optional relay-edge family) in one step.

## When to use it

- Operate **Categories** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `categories`
- Nav: **Subnav → Categories (admin for Apply)**

## Operate from the console (UX)

1. Open **Categories**.
2. Admin: **+ New category** → Save category, or **Apply** on a built-in template.
3. After Apply → **Edit policy** jumps to Policies; **Purge data** / **Delete** for custom categories.
4. Configure relay-edge base URL in Settings so Apply can seed edge families.
5. **Empty / fail:** No categories → API not loaded; Apply disabled → need admin role.
6. **Success:** Policy appears under Policies; Simulator scenarios may be seeded.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Policies](policies.md)
- [Settings](../admin/settings.md)
- [Simulator](simulator.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
