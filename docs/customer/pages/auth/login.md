# Login

## Purpose

Sign in to the embedded operator console — Apple Store–style chapter login with demo credentials, API base URL, or OIDC SSO.

## When to use it

- Operate **Login** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `login`
- Nav: **Shown when unauthenticated (console root)**

## Operate from the console (UX)

1. Open `https://<host>:<port>/` (commonly `:8443` or `:18080` with TLS). Accept self-signed cert once if needed.
2. **Hero chapter:** Read the Relay headline; use **Continue with SSO** when OIDC browser flow is configured, or **Demo sign in** to scroll to credentials.
3. **Sign-in chapter:** Enter username → **Continue** → password → **Sign In** (default demo credentials `demo` / `demo`).
4. Optional: open **Advanced options** for API base URL, tenant, or manual OIDC token exchange.
5. **Remember username** stores only the username locally — never the password.
6. **Empty / fail:** Wrong API URL → health fails; 401 → check demo flags / JWT secret / IdP.
7. **Success:** Light console shell with Overview · Events · … subnav; Health / LIVE indicators populate.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Relay → pubsub → edge (see website Relay stack onboarding).

## Related pages

- [Overview](../console/dashboard.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
