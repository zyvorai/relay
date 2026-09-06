# Zyvor Relay — console UX

The Expo / React Native Web operator console is embedded in the Go binary (`backend/internal/webui/`) and served at `/`.

**Visual system:** Matches **Zyvor Fabric** / [zyvor.dev](https://zyvor.dev) — Apple AirPods palette (`--zf-*`), SF Pro, Fabric link blues. Brand mark is the open orange **Z** (`#ff5a15`) + lowercase **zyvor** lockup. Default theme is **light**.

## Shell

| Region | Job |
|--------|-----|
| **TopBar** (52px) | Left: zyvor lockup + muted **Relay**; right: Search ⌘K, theme, username, sign out |
| **Sidebar** (248 / 60) | Collapse control, primary nav, control-loop shortcuts, attention, live status |
| **Command palette** | Jump to screens / filters |
| **Mobile strip** | Horizontal nav when viewport &lt; 1000px |

## Tokens

See `frontend/src/theme.js` (aligned with Fabric `--zf-*`). Link accent `#0066cc` / `#2997ff`. Brand orange `#ff5a15`.

## Screens

Overview · Events · Event detail · DLQ · Categories · Policies · Providers · Simulator · Settings · Onboarding · Tenants · Login.

Login uses the Fabric-style zyvor lockup + product wordmark **Relay**.

## Product lines

1. Never lose an accepted event.
2. Never knowingly execute a critical action twice.
3. Never call an action successful until verified.
