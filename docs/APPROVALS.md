# Approval tiers

How much human sign-off an action needs should depend on how much it can hurt. A policy picks a tier (**Policies → Approval before acting**, or `approval` on `PUT /v1/policies/{id}`):

| Tier | Who must approve | Typical use |
|---|---|---|
| `none` | Nobody. Acknowledging never runs the action (an operator can still run it by hand) | Notify-only events |
| `single` | One operator | Everyday physical actions |
| `dual` | **Two different operators** (four eyes) | Critical or irreversible actions |
| `auto` | **Nobody**: Revati runs the action after the notification went out | Low-risk, high-volume events |

A policy that sets no tier keeps its old meaning: `require_approval: true` is `single`, otherwise `none`. Saving a tier keeps `require_approval` in step with it.

## Dual approval

- The first operator approves; the action does **not** run. The event shows *1 of 2 approved (alice). Needs one more person.* in the console and in `approvals` on `GET /v1/events/{id}`.
- Approving again as the **same person does not count twice**, and the console disables the button for someone who already approved, so nobody can be their own second approver. Different identities count as different people, including a service account's `key:<name>`.
- The second distinct approval unlocks the action. Further approvals change nothing.
- **It cannot be skipped by hand.** Creating the action manually (the console's *Execute recommended action*, or `POST /v1/events/{id}/actions`, including with a custom command) is refused with `409` until two different people have approved. Other tiers keep letting an operator execute by hand, which is that operator's own decision.
- **A rejection ends it**: any operator rejecting fails the event, and later approvals are ignored.
- The audit trail records each approval ("Approval 1 of 2", "Approval 2 of 2") with who gave it.
- There is no timeout on the second approval. A first approval counts as an acknowledgement, which stops the ack-timeout escalation, so an event waiting for its second person is visible on the event page and under *Needs attention* but will not escalate by itself.

## Auto approval

Auto exists to take people out of the loop where the loop adds nothing, and the rules keep it away from anything dangerous:

- **Never for critical events.** A policy in the `auto` tier must list its severities explicitly, and `critical` (or the wildcard `*`, or an empty list that would include it) is refused when the policy is saved.
- **Not with the Forge decision backend**, which exists to put a human in the decision.
- The action runs once the first notification has been **sent**, so people are told as it happens. It never runs for an event that was already rejected or finished.
- It is recorded for what it is: an `approval/auto` audit entry and an approval by `policy:auto`, and the event page says *automatic (policy)*. Nothing pretends a person approved.
- The impact preview warns: *This policy approves automatically: no person will be asked before the action runs.*

Rollback ([ROLLBACK.md](ROLLBACK.md)) and verification ([VERIFICATION.md](VERIFICATION.md)) still apply after an auto approval, which is what makes the tier safe to use: a bad outcome is caught and undone.

## What an approver sees first

**Review impact** on the event page (or `POST /v1/events/{id}/dry-run`) shows what the action would do, what it would touch, whether it can be undone, how success will be verified, and who must approve, before anyone signs off. See [ACTION_GATEWAY_CONTRACT.md](ACTION_GATEWAY_CONTRACT.md#dry-run-preview-before-approval).

## Not built yet

*Sampled review* of auto-approved actions (a fraction flagged for a person to look at afterwards, to catch a tier that is quietly too permissive) is described below. Storage: migration `015_approvals.sql`.

## Sampled review

In the console: set the percentage in the policy form when the tier is automatic, and answer queued reviews at the top of **Actions**.

To spot-check automatic approvals, give the policy the label `review_sample_percent` (1 to 100):

```json
{"approval": "auto", "severities": ["info"], "labels": {"review_sample_percent": "10"}}
```

That share of automatically approved actions is queued. `GET /v1/reviews?status=pending` lists
them, and a person records the result with `POST /v1/events/{id}/review` and
`{"verdict": "ok"}` or `{"verdict": "problem", "note": "..."}`. API keys cannot review. A review
is a record only: the action has already run.
