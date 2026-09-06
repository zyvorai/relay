# Zyvor Relay — console UX

The Expo / React Native Web operator console is embedded in the Go binary (`backend/internal/webui/`) and served at `/`.

**Visual system:** macOS Terminal–inspired — black canvas, ANSI greens/cyans/ambers/magentas, SF Mono / JetBrains Mono. Default theme is **dark**. Brand mark stays Zyvor orange.

## Shell

| Region | Job |
|--------|-----|
| **Sidebar** (220 / 64) | Z mark + Relay by zyvor, primary nav, control-loop shortcuts, attention, live status |
| **TopBar** | Right cluster: compact Search… (⌘K) + theme + avatar; mobile brand when rail hidden |
| **Command palette** | Jump to screens / filters |
| **Mobile strip** | Horizontal nav when viewport &lt; 1000px |

## Tokens

See `frontend/src/theme.js`. Primary accent `#32d74b` (terminal green). Status uses bright ANSI colors.

## Screens

Overview · Events · Event detail · DLQ · Categories · Policies · Providers · Simulator · Settings · Onboarding · Tenants · Login.

Login is a Terminal.app-style window (traffic lights + prompt).

## Product lines

1. Never lose an accepted event.
2. Never knowingly execute a critical action twice.
3. Never call an action successful until verified.
