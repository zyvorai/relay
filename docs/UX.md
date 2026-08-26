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

**ProductConsoleShell layout** (Aurora-aligned, `frontend/src/components/Shell.js`):

| Region | Component | Job |
|--------|-----------|-----|
| **GlobalNav** (44px frosted) | `GlobalNav.js` | Mark badge + **relay** wordmark, ⌘K search, theme toggle, account menu |
| **Subnav** (underline tabs) | below GlobalNav | Overview · Events · DLQ · Policies · Providers · Simulator · (+ Onboarding if admin) |
| **Left rail** (212px, collapsible) | `ConsoleRail.js` | Tenant card, control-loop stages, attention shortcuts, LIVE/health footer |
| **Mobile rail strip** | `MobileRailStrip` in `ConsoleRail.js` | Horizontal icon row below nav when viewport &lt; 1000px |
| **Main** | screen content | Scrollable workspace below nav |

### Left rail — expanded vs collapsed

| Mode | Width | Behavior |
|------|-------|----------|
| **Expanded** (default) | 212px (180–320 resizable) | Tenant name, mono stage index + label, attention text links, LIVE/health footer |
| **Collapsed** | 56px icon-only | Distinct Feather icon per stage (`inbox`, `bell`, `check-circle`, `zap`, `shield`); attention icons keep amber count badges; footer = status dot with pulse when LIVE |

- Toggle: chevron inline on tenant row, or `[` / `]` keyboard shortcuts
- Resize: drag right edge; double-click edge to collapse
- State persisted in `localStorage` (`relay-rail-width`, `relay-rail-collapsed`)
- Mobile: rail hidden; use **MobileRailStrip** + control-loop section in GlobalNav burger sheet

Reference visual system: [`../aurora/apps/web`](../aurora/apps/web) (`ProductConsoleShell` + `GlobalNav`).

## Visual language

Light/dark toggle (`ThemeToggle` in GlobalNav, persisted via `localStorage`), tokens in `frontend/src/theme.js`. Shell IA from [`../aurora/apps/web`](../aurora/apps/web); glass depth and theatre motion from [`../zeus-os/ui`](../zeus-os/ui). Static mock: `frontend/preview.html`.

### Dual theme

| Mode | Feel | Surfaces |
|------|------|----------|
| **Light** | Apple.com store — white canvas, `#F5F5F7` panels, `#0071E3` primary | `glassNav` frosted nav; soft card shadows |
| **Dark** | Zeus command-deck — near-black navy `#0B0F14`, layered `surface1`/`surface2`, hairline borders | Stronger glass blur, inset highlights via `glassSection()` |

### Palette — Apple.com primary

| Token | Light | Dark | Meaning |
|-------|-------|------|---------|
| `accent` / `ctaBlue` / `blue` | `#0071E3` | `#0A84FF` | Primary actions, links, Accept ring |
| `accentDeep` | `#0077ED` | `#409CFF` | Primary button hover |
| `accentTint` | `#E8F1FD` | `rgba(10,132,255,.16)` | Active filter, palette selection |
| `green` | `#248A3D` | `#30D158` | Semantic success — healthy, verified |
| `amber` | `#BF4800` | `#FF9F0A` | Semantic attention — ACK backlog, escalated |
| `red` | `#D70015` | `#FF453A` | Semantic failure — DLQ, danger |

### iPhone 17 finish accents (non-semantic)

Distinct mist/lavender/sage/deep-blue for tags, secondary buttons, dashboard rings — **not** repurposed as green/amber/red.

| Token | Light | Dark | Use |
|-------|-------|------|-----|
| `mistBlue` / `mistBlueSoft` | `#5B8FB9` / `#E4EEF5` | `#8FB6E3` / `rgba(143,182,227,.16)` | Notify ring, info tags, `tone="mistBlue"` secondary |
| `lavender` / `lavenderSoft` | `#9B87C7` / `#F0EAF8` | `#C4AEE0` / `rgba(196,174,224,.16)` | Ack ring, advisory tags, OIDC secondary |
| `sage` / `sageSoft` | `#6B7F4A` / `#EEF3E4` | `#B7CB94` / `rgba(183,203,148,.16)` | Verify ring, happy-path tags |
| `deepBlue` / `deepBlueSoft` | `#1B3A5C` / `#E6EDF5` | `#6B9FD4` / `rgba(107,159,212,.16)` | Policy MATCH chips, login headline gradient (dark) |

SF Pro system stack. **No orange** in the console (amber is the attention semantic, not iPhone orange).

### Buttons (`components/UI.js` → `Button`)

| `kind` | Appearance | Use |
|--------|------------|-----|
| `primary` (default) | Filled `ctaBlue`, pill; hover → `accentDeep` | ENTER RELAY, SIMULATE primary, APPROVE |
| `secondary` (default) | Outline `accent`; hover → `accentTint` | BACK, REFRESH, EDIT |
| `secondary` + `tone="mistBlue"\|"lavender"\|"sage"` | Soft iPhone fill + matching border | Simulate alt scenario, OIDC |
| `ghost` | Muted text, nav-hover bg | Inactive event filters |
| `danger` | Soft red fill + red label | REJECT, CONFIRM destructive |

### Zeus-derived patterns

- **`GlassKit.js`**: `GlassPanel`, `GlassHero`, `GlassMetricTile`, `GlassChip` — frosted sections with inset highlight.
- **Mission ribbon** (`StatusRibbon`): sticky below scroll; tenant greeting; clickable chips → Events filters.
- **Control-loop rings**: Accept=blue, Notify=mistBlue, Ack=lavender, Verify=sage, Queue=semantic amber/green; collapsible legend (`sessionStorage`).
- **Theatre motion**: `theatreEnter()` stagger + `relay-theatre-enter` keyframes; orbit ring draw animation.

### Other chrome

- **Card** (`elevated`): `glassSection()` + hairline border; hover lift −1px when pressable.
- **Fields**: focus ring `accent`; radius 12, `panel2` background.
- **Subnav**: light uses `navBorder`; dark uses Zeus `hairline`.
- **Command palette**: tone icon wells per screen (finish palette).
- **Rail**: active stage tinted from ring color map.

## Screen contracts

### Login
- Centered glass card: light = frosted white; dark = Zeus command-deck panel with `deepBlue`→`mistBlue` headline gradient.
- OIDC buttons use iPhone-tone secondaries (`lavender`, `mistBlue`).
- Sign-in card: username/password, demo hint, connection URL (defaults to `EXPO_PUBLIC_RELAY_API_URL` or localhost).
- For k3s edge stack use `http://<host>:30808`; for SSH memory deploy use `https://<host>:8080` (or whatever `RELAY_PORT` was set to) — TLS is native/self-signed by default, see [DEPLOYMENT.md](DEPLOYMENT.md).
- When OIDC is enabled server-side, show “OIDC available” (token exchange UI when IdP is wired).
- Errors inline; never leave a silent failure.

### Overview
- Zeus-style hero with mesh gradients (mistBlue/lavender at 5%), integrity score, SVG control-loop rings.
- Sticky **mission ribbon**: tenant + integrity line; chips deep-link to Events (attention, DLQ, ACK).
- `GlassMetricTile` strip; priority P1/P2 action cards with inset left border.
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
