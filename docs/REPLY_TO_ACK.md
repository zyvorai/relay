# Reply to acknowledge

A page does its job when the right person says "I have it". This lets them say so from the page itself,
without signing in to the console: tap a button on a notification, or text back `ACK`.

**Both do exactly one thing: acknowledge.** Neither can approve or reject an action. Approving runs
something in the world, and that stays behind a signed-in session or an API key. A leaked or forwarded
link can at worst stop one page from escalating, and only until it expires.

## Links in notifications

When `REVATI_JWT_SECRET` is set to a real secret (at least 16 characters, not the built-in default) and
`REVATI_PUBLIC_BASE_URL` is the address people's phones can reach, every notification carries an
acknowledge link for that recipient.

| Channel | What the person sees |
|---|---|
| ntfy | An **Acknowledge** action button. The phone sends the request itself; there is no page. |
| Slack | An **Acknowledge** link button that opens a confirm page (see below). |
| Teams, email | An "Acknowledge" link in the message. |
| Webhook (SMS/WhatsApp bridge, custom) | `ack_url` and `ack_post_url` in the notification `variables`. |
| FCM | None. The mobile app acknowledges with the person's own login. |

If the secret is the default or too short, **no links are added**. A link signed with a guessable key
could be forged by anyone who has read the source.

### What a link is

A signed claim of *tenant, event, recipient, expiry* (24 hours). Changing any part breaks the signature.
The key is derived from the server secret with a purpose label, so a link cannot be confused with, or
replayed as, anything else the secret signs. The timeline records who tapped it: `link:<contact>`.

### Why there is a confirm page

Mail scanners, chat unfurlers and browsers fetch links with GET before a person ever sees them. If a GET
acknowledged, those robots would silence real alerts. So:

* `GET /r/ack?t=…` shows the event and a button. It changes nothing.
* `POST /v1/reply/ack?t=…` (the button, or ntfy's action) acknowledges.

Slack incoming webhooks cannot receive button callbacks, so the Slack button is a link to the confirm
page: two taps instead of one, and no Slack app to install.

### Not stored

The links are added to the copy of the notification handed to the provider. They are **not** saved with
the notification record, so someone who can read notifications (a viewer, an API key) cannot use what they
read to acknowledge.

### Late taps

Tapping after the event is verified, failed or otherwise finished does nothing. It never moves a finished
event back to "acknowledged". A second tap is a no-op.

## SMS reply

Off unless `REVATI_SMS_AUTH_TOKEN` is set (your Twilio auth token). In Twilio, point the number's incoming
message webhook (HTTP POST) at:

```
https://<your revati>/v1/inbound/sms?tenant=<tenant id>
```

`REVATI_PUBLIC_BASE_URL` must be exactly the scheme and host Twilio calls, because Twilio signs the full URL.
Revati checks the `X-Twilio-Signature` header; unsigned or wrongly signed requests get 403, and a signature
for one tenant's URL does not work for another's.

Texts back:

* `ACK` (also `OK`, `YES`, `Y`, `GOT`) acknowledges the one open page this person was paged for.
* `ACK 3f9a` names a page when several are open. The code is the last four characters of the event id and
  is added to SMS and WhatsApp pages as "Reply ACK 3f9a".
* With several open and no code, nothing is acknowledged and Revati replies with the list. It never guesses.

An acknowledgement needs **both**: the sender's number must belong to an on-call contact (compared by
digits, so `+1 (555) 010-0100` matches `15550100100`), **and** Revati must have paged that contact for that
event. Knowing an event's code is not enough, and a registered number cannot acknowledge a page it was never
sent. The timeline records `sms:<contact>`.

Revati does not send SMS itself; pages go out through your SMS webhook bridge as before. This only receives
the reply.

## Limits

* Caller ID is not authentication. Someone able to spoof a contact's number *and* get a request past
  Twilio's signature could acknowledge, which is why this can only acknowledge and never approve.
* A link in a notification is a bearer credential for 24 hours. Treat a shared ntfy topic or Slack channel
  as able to acknowledge anything posted in it. Use per-person ntfy topics for anything sensitive.
* Link tokens travel in the query string, so reverse-proxy access logs will contain them. They expire, and
  the confirm page sends no referrer.
* ntfy's http action button works in the ntfy mobile apps, not in a browser tab.
* Slack buttons need a second tap on the confirm page.
* No reply parsing beyond the words above, no other languages, and no inbound email.
* Replies do not carry notes or choose a different decision. To reject or approve, use the console or API.
