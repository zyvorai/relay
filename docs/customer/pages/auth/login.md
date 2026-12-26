# Login

## Purpose

Sign in to the embedded operator console — Terminal.app-style auth window with demo credentials, API base URL, or OIDC SSO.

## When to use it

- Operate **Login** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `login`
- Nav: **Shown when unauthenticated (console root)**

## Operate from the console (UX)

1. Open `https://<host>:<port>/` (commonly `:8443` or `:18080` with TLS). Accept self-signed cert once if needed.
2. In the Terminal login window, enter username and password (default demo credentials `demo` / `demo`), then **./sign-in**.
3. When OIDC is configured, use **Sign in with SSO** (or paste an ID token under **Advanced**).
4. Optional **Advanced**: API base URL, tenant, or manual OIDC token exchange.
5. **Remember username** stores only the username locally — never the password.
6. **Empty / fail:** Wrong API URL → health fails; 401 → check demo flags / JWT secret / IdP.
7. **Success:** Black Terminal console shell with Overview · Events · … rail; Health / LIVE indicators populate.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Overview](../console/dashboard.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
