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
| — | **Categories** | Generic onboarding templates — bundle a Policy + action target + optional relay-edge family into one "Apply" step |
| — | **Onboarding** | Admin-only; shown automatically when a tenant has no policies/scenarios yet |
| — | **Tenants** | Superadmin-only — the tenant registry: add/modify/purge/delete, see [MULTI_TENANCY.md](MULTI_TENANCY.md) |
| — | **Login** | Demo credentials; optional tenant field; API base URL; OIDC status when configured |

**Relay shell layout** (Apple Store–inspired light chrome, `frontend/src/components/Shell.js`):

| Region | Component | Job |
|--------|-----------|-----|
| **Sidebar** (260px / 64px collapsed) | `Sidebar.js` | Relay mark, category icon rail (Overview / Events / DLQ / …), collapse chevron |
| **TopBar** (sticky white bar) | `TopBar.js` | ⌘K search pill, theme toggle, account menu |
| **Subnav** (underline tabs) | `SubnavTabs` in TopBar | Overview · Events · DLQ · Categories · Policies · Providers · Simulator · (+ Settings · Onboarding if admin) — superadmin sessions see **Tenants only** |
| **Mobile nav strip** | `MobileNavStrip` in Sidebar | Horizontal chips when viewport &lt; 1000px |
| **Main** | screen content | Scrollable workspace with editorial section headers |

## Visual language

Apple Store–inspired light console (reference: [apple.com/in/store](https://www.apple.com/in/store)). Tokens in `frontend/src/theme.js`. Theme toggle persists via `localStorage`; default is **light**.

### Dual theme

| Mode | Feel | Surfaces |
|------|------|----------|
| **Light** (default) | Apple Store paper — `#f5f5f7`, Action Blue `#0071e3` | White cards, editorial section titles, pill CTAs |
| **Dark** | Graphite alternate | Dark panels with blue accent |

### Palette

| Token | Light | Meaning |
|-------|-------|---------|
| `accent` / Action Blue | `#0071e3` | Primary CTAs, active nav, links |
| `green` | `#34c759` | Healthy / verified |
| `amber` | `#ff9500` | Attention / ACK backlog |
| `red` | `#ff3b30` | DLQ / critical |

Fonts: **SF Pro / system sans** (display + body), **JetBrains Mono** (mono for IDs and config fields). Login is a chapter-scroll gate (white hero → parchment sign-in); post-login uses editorial section headers ("The latest.", "Attention.") and **StoreCard** product tiles.

### Buttons (`components/UI.js` → `Button`)

| `kind` | Appearance | Use |
|--------|------------|-----|
| `primary` (default) | Action Blue pill | Sign in, Simulate, Approve |
| `secondary` | Outline blue pill | Refresh, secondary actions |
| `ghost` | Muted text | Inactive filters |
| `danger` | Soft red | Reject / resolve destructive |

Static mock: `frontend/preview.html` (keep aligned when tokens change).

## Screen contracts

### Login
- Apple Store chapter scroll: white hero (Relay wordmark, headline, pill CTAs) → parchment sign-in chapter.
- SSO primary CTA when OIDC browser flow configured; **Demo sign in** scrolls to credentials.
- Two-step identify → password with identity chip; remember username only.
- Advanced: API base URL, tenant, manual OIDC token exchange.

### Overview
- Editorial **Overview** header + live status chips (stream, API ready, attention, integrity).
- Inline **category rail** (Events · DLQ · Policies · Simulator).
- P2/P1 priority cards; KPI tiles; reliability signal bars; control-loop integrity panel.
- **The latest.** horizontal carousel of recent events (`EventStoreCard`); provider health section.

### Events
- Filters: All · Attention · Critical · Awaiting Ack · Escalated · Failed · Verified.
- Search; live/poll badge; **StoreCard**-style event tiles with Action Blue control-loop stepper.
- Empty states per filter.

### Event detail
- Hero meta + flow stepper; operator actions (Ack / Approve / Reject); timeline chapter.

### DLQ / Policies / Simulator
- **StoreCard** product grid: eyebrow → title → tagline → meta; action row in card footer.
- DLQ eyebrow **FAILED** (red); policy eyebrow **ENABLED** / **DISABLED**; scenario eyebrow = tag.

### Providers / Settings / Onboarding / Categories / Tenants
- White panel sections; Action Blue primary CTAs; mono fields for config IDs and URLs.

## System chrome (Shell)

- Sticky white TopBar + light Sidebar category rail; underline subnav with Action Blue active state.
- Product context + **live** readiness (`/readyz`) — Ready / Degraded / Unreachable — plus a LIVE dot when stream/poll is connected.
- Attention count badges on Events/DLQ nav links when backlog > 0.
- Theme toggle persists light/dark choice (**default light**).
- Account avatar signs out on press.
- Global dismissible error banner.
- Session persists across page refresh (`sessionStorage.js`).
- ⌘K opens the command palette.

**Implementation note:** the live-status pulse and any future looping animation should use plain `useState` + `setInterval` driving a CSS transition (the same mechanism `MOTION` already uses for hover), not React Native's `Animated.loop`/`Animated.timing` — in this app's react-native-web build, `Animated` reliably completed only the first leg of a loop and then froze.

## Live data

1. Prefer authenticated SSE (`GET /v1/stream` via `fetch` + Authorization).
2. Fall back to 3s polling if stream unsupported.
3. Always poll `/readyz` for shell health independently of store-backed dashboard.

## State → UX mapping

| Event state | Tone | Operator expectation |
|-------------|------|----------------------|
| accepted | blue | Durable; notify pending |
| notifying | mistBlue | Delivery in flight / retrying |
| awaiting_ack | amber | Human must act |
| awaiting_decision | amber | Forge Decision Record open — research & freeze/attest |
| acknowledged | blue | Ready to act |
| action_pending / action_executed / verifying | blue | Loop not closed |
| verified | green | Success only with evidence |
| escalated | lavender | Contract breached; escalate path taken |
| failed | red | Rejected or terminal failure |

## Non-goals (v1 console)

- Contractual 99.99% SLA chrome.
- Bulk/multi-tenant policy management (one tenant's contracts at a time).

## Preview

Static multi-screen catalog mirroring the token table above: `frontend/preview.html` (open in a browser; no backend required).

### Policies
- Grid of contracts: match rules, delivery steps, ACK window, escalations, approval + verify flags.
- **Admin-editable**: create/edit a policy inline (`PolicyForm`) — id, name, event types, severities, channels, ACK timeout, approval/verify toggles — backed by `PUT /v1/policies`. Non-admins get read-only cards.
- MATCH chips are tag-tinted so event-type/severity groups read as distinct at a glance.
- Empty: “No policies loaded” with refresh hint.

### Providers
- List with type, success rate, healthy / unconfigured / unhealthy.
- Copy reinforces: providers are replaceable; Relay owns the loop. **Endpoints are edited under Settings.**

### Settings (admin)
- Nav: **Settings** · `/settings` · `GET/PUT /v1/settings` — **full config surface** ([UX_SETTINGS.md](UX_SETTINGS.md))
- Identity: demo, JWT, public URL, OIDC (issuer/client/secret/redirect/groups) — hot-applied
- Process: storage, database URL, TLS paths, addr, workers — saved; **restart** to take effect
- Act/verify/notify/Forge — hot-applied
- Secrets are write-only; blank keeps previous value

### Simulator
- **Admin-editable scenario library**, not a fixed catalog: each scenario is an event template (label, event type, severity, tag, description, sample payload) stored via `PUT /v1/scenarios` / deleted via `DELETE /v1/scenarios/{id}`. The Fasal set ships as **editable demo seed data** — see [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md).
- Scenario **StoreCard** tiles with tag eyebrow and Run / Delete actions.
- Manual intake: type, severity, source, idempotency key → `POST /v1/events`.
- Running a scenario opens the resulting event detail.

### Onboarding
- Admin-only, shown automatically when a tenant has no policies or scenarios yet (`needsOnboarding` in `AppContext`), and reachable anytime from the nav.
- Two-step guided setup reusing the same `PolicyForm` / `NewScenarioForm` components as Policies/Simulator — no separate onboarding-specific data model.
- Completion state links to Simulator (run the new scenario) or Dashboard.

### Categories
- Cards for each generic onboarding template — a "sensor kind" (built-in: Farm, Firewater, Remote Edge, Fleet) — plus any admin-created custom category.
- **Apply** (deploy) does three things in one step: upserts the bundled Policy, merges the category's action target into Settings, and (when a relay-edge base URL is configured) best-effort seeds/enables the matching relay-edge family — each step reported independently so a relay-edge outage never blocks the Policy/action-target steps.
- **Purge data** reverses that for this one category only (confirm dialog required): deletes its Policy, every event matching that policy's event types, and best-effort disables its relay-edge family — other categories and the rest of the tenant are untouched. See [MULTI_TENANCY.md](MULTI_TENANCY.md#category-scoped-deploy-and-purge-sensor-kinds).
- Built-in categories are read-only (edit the *resulting* policy after Apply instead) but still purgeable/re-applyable; custom categories are fully admin-editable (`PUT`/`DELETE /v1/categories/{id}`).

### Tenants
- **Superadmin-only** — see [MULTI_TENANCY.md](MULTI_TENANCY.md) for the full model. Not scoped to any tenant's data; the nav collapses to this single screen for a superadmin session.
- Cards show id/name/status/template; **Edit** renames/re-describes an existing tenant inline (id is fixed once created); **Purge data** wipes a tenant's events/policies/categories/settings but keeps the registry row (re-login falls back to env defaults); **Delete** removes the tenant entirely. Purge/Delete both require a confirm dialog.
- **+ New tenant** form: id (`[a-z0-9-]{2,40}`), name, description, and an optional built-in template (`demo`, `sensors`) that also seeds starter demo-login settings and the built-in category catalog. The generated demo password is shown once, in a toast, at creation time — it cannot be retrieved again (Settings masks it forever after).
- Every tenant CRUD action, plus category apply/purge and Settings changes, writes a durable admin-audit entry (actor/action/target/time) — see [MULTI_TENANCY.md](MULTI_TENANCY.md#admin-action-audit-trail). No in-console viewer yet; retrieve via `GET /v1/admin-audit`.
