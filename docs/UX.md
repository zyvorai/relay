# Zyvor Relay — complete UX

The React Native / Expo console is a **reliability command center**, not an admin CRUD app. Operators prove the control loop: Accept → Notify → Ack → Act → Verify.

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
| 03 | **Policies** | Buyer-readable reliability contracts (match, ACK, escalation, approval, verify) |
| 04 | **Providers** | Explicit, replaceable notification / bus dependencies (on-prem mocks + webhooks; cloud optional) |
| 05 | **Simulator** | PoV failure scenarios + optional manual event intake |
| — | **Login** | Demo credentials; API base URL; OIDC status when configured |

Mobile: bottom nav. Tablet/desktop: left sidebar command center.

## Visual language

| Token | Meaning |
|-------|---------|
| Near-black surfaces + green `#72F5A7` | Primary reliability accent |
| Amber | Operator attention (ACK backlog, escalated) |
| Red | Broken contract, failed, DLQ |
| Blue | In-progress infrastructure state |

Preserve this system; do not invent a second brand language.

## Screen contracts

### Login
- Brand-first left/hero panel with product lines.
- Sign-in card: username/password, demo hint, connection URL (defaults to `EXPO_PUBLIC_RELAY_API_URL` or localhost).
- For k3s edge stack use `http://<host>:30808`; for SSH memory deploy use `http://<host>:8080`.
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
- Empty: “No policies loaded” with refresh hint.

### Providers
- List with type, success rate, healthy / unconfigured / unhealthy.
- Copy reinforces: providers are replaceable; Relay owns the loop.

### Simulator
- Scenarios: irrigation-critical, disease-critical, fertigation-critical, soil-moisture-critical, pump-control, spray-advisory, frost-alert, crop-advisory, weather-advisory, notification-failure, verification-failure. See [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md).
- Manual intake: type, severity, source, idempotency key → `POST /v1/events`.
- Running a scenario opens the resulting event detail.

## System chrome (Shell)

- Header: product context + **live** readiness (`/readyz`) — Ready / Degraded / Unreachable.
- Live pulse when event stream or poll refresh is healthy.
- Attention count on Events nav when backlog > 0.
- Global dismissible error banner.
- Sign out in sidebar.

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

- Policy editor CRUD (read + explain only; API `PUT` exists for ops tooling).
- Full OIDC browser redirect dance (show readiness; exchange when token provided).
- Contractual 99.99% SLA chrome.

## Preview

Static multi-screen catalog: `frontend/preview.html`.
