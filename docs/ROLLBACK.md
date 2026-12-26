# Automatic rollback (compensation)

Revati never calls an action successful until the outcome is verified. **Rollback** adds the other half: when an executed action *fails* verification, Revati can undo it automatically instead of leaving a half-applied physical change for someone to find.

```text
accept → notify → ack → act → verify ──ok──────────────→ verified
                              └─failed→ rollback ─────→ compensated
                                          └─cannot run→ failed (+ DLQ, manual intervention)
```

## When it runs

A verification **fails** when:

- an operator records a failed verification (Actions → *Record failure*, or `POST /v1/actions/{id}/verify` with `{"state":"failed"}`), or
- automatic verification (the HTTP probe) uses up all its attempts without confirming the outcome. This is now recorded as a failed verification with the error as evidence, instead of leaving the event stuck in `verifying`.

Then, if a rollback is defined, Revati queues it; the event moves to `compensating` and, once the gateway has executed it, to `compensated` (terminal).

## Defining the rollback

Two places, the event's own winning over the policy's:

1. **On the event**, as the inverse of its recommended action. This is the natural place: whatever recommends `irrigation.start` knows that `irrigation.stop` undoes it.

   ```json
   "recommended_action": {
     "target": "farm-controller", "command": "irrigation.start", "payload": { "zone": "A4" },
     "compensation": { "command": "irrigation.stop", "payload": { "zone": "A4" } }
   }
   ```

2. **On the policy**, as a default for events that do not carry one: *Policies → Rollback command / target / payload*, or `compensation` on `PUT /v1/policies/{id}`. The target defaults to the forward action's target.

An event-level rollback with no command is ignored (the policy's applies, if any). The simulator's irrigation scenarios carry `irrigation.stop`, so *simulate: Action verification timeout* shows the whole path.

## Guarantees

- **At most one rollback per action.** It is sent to the gateway with the Idempotency-Key `comp/<forward action id>`, derived from the forward action, so retries, repeated failure reports and redelivered jobs cannot run it twice. See [ACTION_GATEWAY_CONTRACT.md](ACTION_GATEWAY_CONTRACT.md#rollback-compensation).
- **A verified outcome stands.** A failure reported after the event was verified does not roll anything back; a `verified` reported after a rollback started does not flip the event back.
- **Nothing is rolled back that never ran.** If the forward action did not execute, the event fails as before.
- **A rollback that cannot run is loud.** After its attempts, the job lands in the DLQ, the rollback action is marked `failed`, the event is `failed`, and the audit trail says "manual intervention required".

## Seeing it

Events show **ROLLING BACK** / **ROLLED BACK** and are listed under *needs attention*. The Actions screen shows the rollback as its own action ("Rollback of act_…") and marks the original as *rolled back*. The event timeline records `compensation requested` and `compensation executed` with the reason.

## Limits

- A rollback is **not itself verified**. If you must confirm it took effect, probe it in the gateway.
- One rollback step, no chains and no "undo the undo".
- `compensated` events are terminal and are deleted by [retention](DEPLOYMENT.md#data-retention-and-export) like other finished events.
- Storage: migration `013_compensation.sql` (policy `compensation`, action `kind` and `compensates_action_id`).
