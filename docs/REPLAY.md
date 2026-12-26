# Replaying an event

`POST /v1/events/{id}/replay` re-drives an event from a stage. It needs an **operator** token and a
`reason`, which is written to the event's audit trail with who asked.

| Stage | What happens | What does not |
|---|---|---|
| `notify` | The policy's initial notifications are sent again, as new messages. | State, approvals, acknowledgements and the escalation timer are untouched. It never re-enters the wait for an ack and never re-runs auto-approval. |
| `restart` | A new event is accepted, copied from this one (`data.replayed_from`, `tags.replayed_from`, same correlation id). | The original is not modified. It is refused unless the original is **finished** (verified, failed, compensated or escalated), so one incident never runs twice at once. |

A restarted event goes through the policy, the payload schema and the approval tier exactly like a
new event. If the policy says `dual`, a restart waits for two approvers. A restart can never act
without the approval the policy demands.

```sh
curl -X POST $REVATI/v1/events/evt_…/replay -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"stage":"restart","reason":"controller firmware fixed; re-run the irrigation"}'
```

## There is no "act" stage

Replaying an action is what the idempotency key exists to prevent. If an action job is stuck, replay it
from the dead-letter queue (`/v1/dlq`), which re-runs it under the **same** key so the gateway can
recognise a repeat. To run an action again on purpose, `restart` the event and approve the new one.

## Notes

- Two identical replays within the same second collapse into one (the restart key is per original and
  second; the notification key includes the second).
- A replayed `notify` on an event with no matching policy is refused (409), since there is no one to notify.
