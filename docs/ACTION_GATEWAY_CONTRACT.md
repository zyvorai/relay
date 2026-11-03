# Action Gateway contract

Relay executes critical actions by HTTP POST to a configured Action Gateway / controller adapter.

**Product:** Zyvor Relay · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · Stub: [examples/fasaljet-adapter](../examples/fasaljet-adapter)

## Request

```http
POST /v1/actions HTTP/1.1
Content-Type: application/json
Idempotency-Key: <stable key for this action intent>
```

```json
{
  "action_id": "act_…",
  "event_id": "evt_…",
  "command": "irrigation.start",
  "payload": { "zone": "A4", "duration_minutes": 15 }
}
```

| Field | Notes |
|-------|-------|
| `Idempotency-Key` | **Required.** Persist before side effect; retries must return the same result without re-actuating. |
| `command` | From policy / event `recommended_action.command` (e.g. `irrigation.start`, `fertigation.start`) |
| `payload` | Opaque to Relay; adapter maps to FasalJet / controller API |

Act runs on the **action worker pool** (`execute_action` jobs), separate from notify workers — [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume).

```bash
RELAY_ACTION_TARGETS=farm-controller=http://<adapter-host>:8091/v1/actions
```

Built-in gateway: `cmd/action-gateway` (same contract). FasalJet staging stub: `examples/fasaljet-adapter`.

## Response (success)

HTTP 2xx:

```json
{
  "provider_id": "fj_…",
  "state": "executed",
  "evidence": { "zone": "A4" }
}
```

Optional headers: `X-Action-ID`, `X-Idempotent-Replay: true` on duplicate keys.

## Failure

Non-2xx → Relay marks the action attempt failed and retries per job policy / circuit breaker. Do **not** return 2xx unless the side effect was applied or a prior successful result is being replayed.

## Verification (separate)

Verification is **not** implied by a 2xx from Act. Production uses HTTP probes:

- Event `data.verification_probe`: `{ "url", "method?", "json_path?", "expect?" }`
- Or `RELAY_VERIFY_PROBE_URL`

Demo path (no probe) still auto-verifies after delay — **PoV only**.

## Dry-run (preview before approval)

The console's **Review impact** and `POST /v1/events/{id}/dry-run` show an approver what an action would do before they approve it. Relay asks the gateway, using a **separate endpoint** so a preview can never be mistaken for the real thing:

```http
POST <target url>/dry-run HTTP/1.1          # e.g. POST /v1/actions/dry-run
X-Relay-Dry-Run: true
```

```json
{ "action_id": "act_…", "event_id": "evt_…", "command": "irrigation.start", "payload": { "zone": "A4" }, "dry_run": true }
```

```json
{
  "dry_run": true,
  "would_execute": true,
  "summary": "would open valve A4",
  "affected": [ { "kind": "valve", "id": "A4", "change": "closed -> open" } ],
  "warnings": [ "pump P1 shares this line" ]
}
```

- **A dry run must not actuate, persist or reserve anything**, and Relay sends no `Idempotency-Key` with it, so a later real request with the same key still executes for the first time. (The reference gateway adds a warning if that key has already run.)
- **`"dry_run": true` in the response is mandatory.** A reply without it is discarded and reported as an error. That is the guard against a gateway whose router happens to answer at that path by actually executing.
- **Optional.** `404`, `405` or `501` mean "this target cannot preview"; Relay then tells the approver it cannot show what the action would change, and warns, instead of guessing. Nothing breaks for gateways without it.
- Relay only sends previews to targets whose URL ends in `/v1/actions` (the documented shape) and never to anything else. `mock://` targets answer locally.
- The preview also reports what Relay itself knows: whether a rollback is defined, how the outcome will be verified (signals, quorum, stability window, deadline) and who must approve, with warnings for gaps such as "no rollback" or "nothing verifies this and there is no deadline".

## Rollback (compensation)

A rollback is declared per event or per policy. An event can carry the inverse of its own action in `data.recommended_action.compensation` (`command`, optional `target` and `payload`), which is the natural place because whatever recommended `irrigation.start` knows that `irrigation.stop` undoes it; a policy can declare a default `compensation` with the same fields for events that do not. The event's own wins; one without a command is ignored. Relay runs the rollback automatically when an **executed** action fails verification: an operator records a failed verification, or automatic verification uses up its attempts. The rollback is a second ordinary request to the same gateway:

```http
POST /v1/actions HTTP/1.1
Idempotency-Key: comp/<action id of the forward action>
```

```json
{
  "action_id": "act_…",
  "event_id": "evt_…",
  "command": "irrigation.stop",
  "payload": { "zone": "A4" },
  "kind": "compensation",
  "compensates_action_id": "act_…"
}
```

- The `Idempotency-Key` is derived from the forward action, so however many times Relay retries or is told about the failure, **at most one rollback is ever requested** for an action. It is different from the forward key, so a gateway that persists keys will not mistake it for a replay of the forward action.
- `kind` and `compensates_action_id` appear **only** on rollbacks; forward requests are unchanged.
- The target defaults to the forward action's target; the policy can override it.
- The same rules as Act apply: persist the key before the side effect, replay the stored result on a repeat, and return 2xx only when the rollback was applied.
- Event states: `verifying` or `action_executed` → `compensating` → `compensated` (terminal). If the gateway cannot execute the rollback after the job's attempts, the job goes to the DLQ and the event is marked `failed` with the audit entry "Rollback could not be executed; manual intervention required".
- No rollback is attempted when the forward action itself never executed (nothing is known to need undoing), when the event is already verified, or when no rollback is configured; those events end `failed` as before.
- A rollback is **not** verified. If you need to confirm it took effect, probe it in the gateway.

## Customer Week-2 (live FasalJet)

1. Keep this HTTP surface.  
2. Inside the adapter, call FasalJet APIs with customer credentials.  
3. Point `verification_probe` at soil/flow/controller telemetry.  
4. Pass `scripts/check-prod-config.sh` before claiming production.
