# Outbound webhooks

Revati can POST a signed JSON message to your systems whenever something happens to an event: it was
accepted, notified, acknowledged, escalated, an action ran, a verification passed or failed.

Manage endpoints with `/v1/webhooks` (admin, signed in as a user; an API key cannot create or edit
webhooks, so a leaked key cannot redirect your event stream).

```sh
curl -X POST $REVATI/v1/webhooks -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"ops-bridge","url":"https://ops.example.com/revati","events":["verification.*","event.failed"]}'
# → 201 {"id":"wh_…","secret":"whsec_…", …}   the secret is shown once
curl -X POST $REVATI/v1/webhooks/wh_…/test -H "Authorization: Bearer $TOKEN"     # sends webhook.test
curl $REVATI/v1/webhooks/wh_…/deliveries -H "Authorization: Bearer $TOKEN"        # status, attempts, response
```

## Topics

`events` takes exact topics, `*`, or globs such as `verification.*`.

| Topic | When |
|---|---|
| `event.accepted` | The event was durably accepted |
| `event.notified` | A notification was sent |
| `event.acknowledged` | Someone acknowledged it |
| `event.escalated` | The ack timeout expired and the next step ran |
| `event.failed` / `event.rejected` | Terminal failure / an operator rejected it |
| `event.suppressed` | Accepted but nobody was paged: a silence, a repeat of an earlier event, or an inhibiting event covered it |
| `approval.approved` | An approval was recorded |
| `action.requested` / `action.executed` / `action.failed` | The action gateway lifecycle |
| `verification.verified` / `verification.failed` | The outcome was (not) proven |
| `compensation.executed` / `compensation.failed` | The rollback ran |
| `webhook.test` | Only from the test button |

## The message

```json
{"id":"msg_…","type":"verification.verified","created_at":"2026-11-04T10:31:02Z","tenant_id":"acme",
 "data":{"event":{ …the event… },"details":{ …the audit details… }}}
```

## Verifying the signature

Signing follows the [Standard Webhooks](https://www.standardwebhooks.com) specification, so any of its
libraries verifies Revati's messages. Three headers:

- `webhook-id`: the message id, **the same on every retry**. Use it to dedupe.
- `webhook-timestamp`: Unix seconds. Reject anything more than five minutes from your clock.
- `webhook-signature`: `v1,` + base64 of HMAC-SHA256 over `"<id>.<timestamp>.<raw body>"`, keyed with the
  base64-decoded part of the secret after `whsec_`.

Verify against the **raw body bytes**, before parsing. In Go, `webhook.Verify` in
`backend/internal/webhook` does exactly this (constant-time comparison, timestamp tolerance, several
space-separated signatures accepted).

## Delivery behaviour

- A `2xx` answer is success. Anything else, a timeout (10 s) or a connection error is retried with
  backoff, eight attempts in all, then the message goes to the dead-letter queue (`/v1/dlq`, where it can be
  replayed). Redirects are **not** followed.
- Retries resend identical bytes with the same `webhook-id` and a fresh timestamp and signature.
- Delivery is **at least once**. Your endpoint must tolerate a repeat; the `webhook-id` makes that easy.
- Ordering is not guaranteed across topics.
- Rotating a secret (`POST /v1/webhooks/{id}/rotate-secret`) takes effect immediately; messages already
  queued are signed with the new secret when they are next attempted. There is no overlap window.
- Private and loopback addresses are allowed (on-premises receivers live there). Link-local addresses
  such as the cloud metadata service `169.254.169.254` are refused at connect time.

## What is and is not guaranteed

The three laws apply to events and actions. A webhook is announced from the audit write, so a crash in
the instant between the audit write and queueing the delivery loses that one notification, never the
event. If you need every transition with no gap, read `/v1/events/export` or the event timeline.

The signing secret is stored in the database as given, because Revati has to compute the HMAC on every
delivery. Protect database backups accordingly. It is never returned after creation or rotation.
