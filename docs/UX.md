# Zyvor Relay — console UX

The Expo / React Native Web operator console is embedded in the Go binary (`backend/internal/webui/`) and served at `/`.

**Visual system:** Zyvor / Kryton-aligned — orange accent (`#cc420a` light / `#f97316` dark), Z mark, Outfit + Source Sans 3, cool gray surfaces. Reference: Kryton operator UI and [zyvor.dev](https://zyvor.dev).

## Shell

| Region | Job |
|--------|-----|
| **Sidebar** (220 / 64) | Z mark + Relay by Zyvor (links to zyvor.dev), primary nav, control-loop shortcuts, attention, live status |
| **TopBar** | Right cluster: compact Search… (⌘K) + theme + avatar sign-out; mobile brand when rail hidden |
| **Command palette** | Jump to screens / filters |
| **Mobile strip** | Horizontal nav when viewport &lt; 1000px |

## Tokens

See `frontend/src/theme.js`. Primary CTA and active nav use Zyvor orange. Status greens/ambers/reds stay semantic.

## Screens

Overview · Events · Event detail · DLQ · Categories · Policies · Providers · Simulator · Settings · Onboarding · Tenants · Login.

Login is a centered Zyvor auth card (not Apple Store chapter scroll).

## Product lines

1. Never lose an accepted event.
2. Never knowingly execute a critical action twice.
3. Never call an action successful until verified.
