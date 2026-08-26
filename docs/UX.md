# Zyvor Relay — complete UX

The React Native / Expo console is a **reliability command center** that operators use both to prove the control loop (Accept → Notify → Ack → Act → Verify) and to configure it — policies and scenarios are admin-editable, not fixed. The console is embedded into the Go binary (`backend/internal/webui/`, `go:embed dist/`) and served at `/` on the same port as the API — no separate static host or reverse proxy.

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

## Product lines (always visible in tone)

1. Never lose an accepted event.
2. Never knowingly execute a critical action twice.
3. Never call an action successful until verified.

## Information architecture

| Nav | Screen | Job |
|-----|--------|-----|
| 01 | **Overview** | Control-loop integrity, metrics, attention strip, recent events, provider snapshot |
| 02 | **Events** | Filterable ledger + search; five-stage rail on every card |
| — | **Event detail** | Operator decisions, deliveries, actions, verification evidence, forensic timeline |
| 03 | **DLQ** | Failed jobs past max attempts — replay or resolve |
| 04 | **Policies** | Admin-editable reliability contracts (match, ACK, escalation, approval, verify) |
| 05 | **Providers** | Explicit, replaceable notification / bus dependencies (on-prem mocks + webhooks; cloud optional) |
| 06 | **Simulator** | Admin-editable scenario library (event templates) + manual event intake |
| — | **Onboarding** | Admin-only; shown automatically when a tenant has no policies/scenarios yet |
| — | **Login** | Demo credentials; API base URL; OIDC status when configured |

**Top navbar, not a sidebar** — a fixed, frosted-glass header (`frontend/src/components/Shell.js`) holds brand, nav links, live/health status, theme toggle, and account menu on wide viewports; a hamburger-driven dropdown below the header on narrow ones. There is no left-rail command center.

## Visual language

Light/dark toggle (`ThemeToggle` in the header, persisted via `localStorage`), tokens in `frontend/src/theme.js`. Static mock aligned with the live app: `frontend/preview.html`.

### Palette

| Token | Light | Dark | Meaning |
|-------|-------|------|---------|
| `accent` / `ctaBlue` / `blue` | `#0071E3` | `#2997FF` | Primary actions, links, eyebrows, active nav, filter chips |
| `accentDeep` | `#0058B0` | `#0071E3` | Primary button hover (Apple.com darken-on-hover) |
| `accentTint` | `#E8F1FD` | `rgba(41,151,255,.16)` | Active nav background, toggle track when on |
| `heroText` / `heroMuted` | `#F5F5F7` / `#A1A1A6` | same | Login hero panel copy on `darkDeep` |
| `green` | `#0F7B4F` | `#6EE7B7` | Success — verified, healthy |
| `amber` | `#8A5A00` | `#FBBF24` | Attention — ACK backlog, escalated |
| `red` | `#B3261E` | `#FCA5A5` | Broken — failed, DLQ, danger buttons |
| `mistBlue` / `mistBlueSoft` | `#5B8FB9` / `#E4EEF5` | `#8FB6E3` / `rgba(143,182,227,.16)` | iPhone 17 Mist Blue — default secondary button tint |
| `lavender` / `lavenderSoft` | `#9B87C7` / `#F0EAF8` | `#C4AEE0` / `rgba(196,174,224,.16)` | iPhone 17 Lavender — optional secondary `tone`, tags |
| `sage` / `sageSoft` | `#6B7F4A` / `#EEF3E4` | `#B7CB94` / `rgba(183,203,148,.16)` | iPhone 17 Sage — optional secondary `tone`, tags |
| `deepBlue` / `deepBlueSoft` | `#1B3A5C` / `#E6EDF5` | `#6B9FD4` / `rgba(107,159,212,.16)` | iPhone 17 Pro Deep Blue — gradients/tags only |

Neutral surfaces follow Apple.com grays (`#F5F5F7`, `#1D1D1F`, `#D2D2D7`, `#6E6E73`). Archivo (display) + Inter (body) self-hosted webfonts. **No orange anywhere** in the console — preserve this system; do not invent a second brand language.

### Buttons (`components/UI.js` → `Button`)

| `kind` | Appearance | Use |
|--------|------------|-----|
| `primary` (default) | Filled `ctaBlue`, white label; hover → `accentDeep` | ENTER RELAY, APPROVE & EXECUTE, RUN SCENARIO |
| `secondary` | Soft iPhone finish tint (default `mistBlue`); optional `tone="lavender"` \| `"sage"` | BACK, REFRESH, EDIT, OIDC secondary |
| `danger` | Soft red fill + red label | REJECT |

Finish tones (`lavender` / `sage` / `mistBlue`) are also used for **non-semantic** variety on scenario category tags and policy MATCH chips (`tagColor()`). They must never replace green/amber/red event-state semantics.

### Other chrome

- **Toggle** (`Toggle`): active track `accentTint`, thumb `accent` (not green).
- **Fields**: focus ring `accent`.
- **Nav links**: active label `accent`, background `accentTint`.

## Screen contracts

### Login
- Brand-first left/hero panel with product lines (`heroText` / `heroMuted` on `darkDeep`; headline gradient `accent` → `mistBlue`).
- Sign-in card: username/password, demo hint, connection URL (defaults to `EXPO_PUBLIC_RELAY_API_URL` or localhost).
- For k3s edge stack use `http://<host>:30808`; for SSH memory deploy use `https://<host>:8080` (or whatever `RELAY_PORT` was set to) — TLS is native/self-signed by default, see [DEPLOYMENT.md](DEPLOYMENT.md).
- When OIDC is enabled server-side, show “OIDC available” (token exchange UI when IdP is wired).
- Errors inline; never leave a silent failure.

### Overview
- Integrity score from accepted / DLQ / verified signals.
- Metrics: accepted, awaiting ACK, verified, DLQ.
- **Needs attention** strip when `awaiting_ack`, `escalated`, or `dlq` > 0 — deep-links into Events with the matching filter.
- Recent events (tap → detail).
- Provider health + reliability signals (notify success, ACK rate, duplicates, escalated).
- Under load, notify is async (job queues); Overview counters may show `notifying` / awaiting backlog while Accept stays fast — see [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume).
- Empty: prompt to run a simulator scenario.

### Events
- Filters: All · Attention · Critical · Awaiting ACK · Escalated · Failed · Verified.
- Search across type, source, id, policy.
- Live badge when stream/poll is connected.
- Empty states per filter.
- Card shows severity, age, and five-stage rail.

### Event detail
- Identity, severity, policy, idempotency, correlation.
- Five-stage rail for current state.
- Operator actions by state:
  - `accepted` / `notifying` / `awaiting_ack` → Acknowledge · Approve & execute · Reject
  - `awaiting_decision` → Human freezes/attests in Forge (when `decision_backend=forge`); Relay polls until Frozen
  - `acknowledged` → Execute recommended action
  - terminal (`verified` / `failed` / `escalated`) → read-only with explanation
- Panels: notification attempts, action intents, **verification evidence**, immutable timeline.
- Back returns to Events (preserving filter when possible).

### Policies
- Grid of contracts: match rules, delivery steps, ACK window, escalations, approval + verify flags.
- **Admin-editable**: create/edit a policy inline (`PolicyForm`) — id, name, event types, severities, channels, ACK timeout, approval/verify toggles — backed by `PUT /v1/policies`. Non-admins get read-only cards.
- MATCH chips are tag-tinted (see Visual language) so event-type/severity groups read as distinct at a glance.
- Empty: “No policies loaded” with refresh hint.

### Providers
- List with type, success rate, healthy / unconfigured / unhealthy.
- Copy reinforces: providers are replaceable; Relay owns the loop.

### Simulator
- **Admin-editable scenario library**, not a fixed catalog: each scenario is an event template (label, event type, severity, tag, description, sample payload) stored via `PUT /v1/scenarios` / deleted via `DELETE /v1/scenarios/{id}`. The Fasal set (irrigation-critical, disease-critical, fertigation-critical, …) ships as **editable demo seed data**, not a hardcoded assumption — see [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) for the seed rationale.
- Scenario cards tag-tint by category (`tagColor()` in `components/UI.js`) so cards are visually distinguishable.
- Manual intake: type, severity, source, idempotency key → `POST /v1/events`.
- Running a scenario opens the resulting event detail.

### Onboarding
- Admin-only, shown automatically when a tenant has no policies or scenarios yet (`needsOnboarding` in `AppContext`), and reachable anytime from the nav.
- Two-step guided setup reusing the same `PolicyForm` / `NewScenarioForm` components as Policies/Simulator — no separate onboarding-specific data model.
- Completion state links to Simulator (run the new scenario) or Dashboard.

## System chrome (Shell)

- Fixed, frosted-glass top navbar (`backdrop-filter: saturate(1.8) blur(20px)`, matching apple.com's own nav recipe) that overlays scrolling content rather than pushing it down.
- Product context + **live** readiness (`/readyz`) — Ready / Degraded / Unreachable — plus a LIVE dot that visibly pulses (CSS transition, not React Native's `Animated` API — see implementation note below) only when the stream/poll is actually connected.
- Attention count badges on Events/DLQ nav links when backlog > 0.
- Theme toggle (☀/☾) persists light/dark choice.
- Account menu (desktop) / hamburger dropdown (mobile) for session info and sign-out — no sidebar.
- Global dismissible error banner.
- Session persists across page refresh (`sessionStorage.js` — was a known bug: refreshing used to log the user out).

**Implementation note:** the live-status pulse and any future looping animation should use plain `useState` + `setInterval` driving a CSS transition (the same mechanism `MOTION` already uses for hover), not React Native's `Animated.loop`/`Animated.timing` — in this app's react-native-web build, `Animated` reliably completed only the first leg of a loop and then froze (verified by sampling computed opacity over time), regardless of native vs. JS driver or `loop()` vs. a manual recursive callback.

## Live data

1. Prefer authenticated SSE (`GET /v1/stream` via `fetch` + Authorization).
2. Fall back to 3s polling if stream unsupported.
3. Always poll `/readyz` for shell health independently of store-backed dashboard.

## State → UX mapping

| Event state | Tone | Operator expectation |
|-------------|------|----------------------|
| accepted | blue | Durable; notify pending |
| notifying | blue | Delivery in flight / retrying |
| awaiting_ack | amber | Human must act |
| awaiting_decision | amber | Forge Decision Record open — research & freeze/attest |
| acknowledged | blue | Ready to act |
| action_pending / action_executed / verifying | blue | Loop not closed |
| verified | green | Success only with evidence |
| escalated | amber | Contract breached; escalate path taken |
| failed | red | Rejected or terminal failure |

## Non-goals (v1 console)

- Contractual 99.99% SLA chrome.
- Bulk/multi-tenant policy management (one tenant's contracts at a time).

## Preview

Static multi-screen catalog mirroring the token table above: `frontend/preview.html` (open in a browser; no backend required).
