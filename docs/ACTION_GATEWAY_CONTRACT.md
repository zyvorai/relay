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

## Customer Week-2 (live FasalJet)

1. Keep this HTTP surface.  
2. Inside the adapter, call FasalJet APIs with customer credentials.  
3. Point `verification_probe` at soil/flow/controller telemetry.  
4. Pass `scripts/check-prod-config.sh` before claiming production.
