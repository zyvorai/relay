# On-call: people, teams, schedules

Escalation steps can name **who** to page instead of one fixed recipient in the event. Revati resolves
the names **at the moment the page goes out**, so the person on call then is the one paged, not whoever
was on call when the policy was written.

## The pieces

| | What it is |
|---|---|
| **Person** (`/v1/contacts`) | Someone Revati can notify: a name and an address per channel (`sms`, `email`, `fcm`, `ntfy`). They do not need a console login. A person can be switched off. |
| **Team** (`/v1/teams`) | A named group. Paging a team pages every member who is switched on, once each. |
| **Schedule** (`/v1/schedules`) | Who is on call over time: one or more **layers**, optional **cover** (overrides), and an optional **fallback** person. |
| **Target** | `{kind: contact\|team\|schedule, id}`. A policy's `initial_targets`, and each escalation step's `targets`, are lists of these. |

## Schedules

- A **layer** rotates its `participants` every `rotation.every` `hours` or `days`, starting with the first
  person at `start`. **Days are calendar days in the schedule's time zone**, so a handoff at 09:00 stays at
  09:00 local time across a daylight-saving change; **hours** are absolute.
- Layers are listed highest priority first. The first layer that has someone on shift wins. Use a second
  layer with a `window` (for example 22:00 to 06:00 on weekdays) for a night rota that sits on top of the
  daytime one. A window that crosses midnight belongs to the weekday it starts on.
- **Cover** (an override) puts a person on call for a period and beats every layer. Operators can arrange
  it (`POST /v1/schedules/{id}/overrides`); the later start wins if two overlap.
- **Fallback**: if no layer has anyone on shift (a gap, or before the start), the fallback person is paged.
- Preview: `GET /v1/schedules/{id}/oncall?at=…` says who is on call; `GET /v1/schedules/{id}/shifts` lists
  the next 14 days (up to 90).

```json
{ "name": "Plant primary", "timezone": "Europe/Berlin", "fallback": "shift-lead",
  "layers": [
    { "name": "nights", "participants": ["ana"], "start": "2026-11-02T20:00:00Z",
      "rotation": {"every": 1, "unit": "days"}, "window": {"from": "22:00", "to": "06:00", "days": [1,2,3,4,5]} },
    { "name": "days", "participants": ["bo", "cy", "di"], "start": "2026-11-02T08:00:00Z",
      "rotation": {"every": 7, "unit": "days"} } ] }
```

## Routing a policy

```json
{ "initial_targets": [{"kind": "schedule", "id": "primary"}],
  "ack_required": true, "ack_timeout_seconds": 300,
  "escalations": [ {"channel": "sms", "after_seconds": 300, "targets": [{"kind": "team", "id": "ops"}]},
                   {"channel": "sms", "after_seconds": 900, "targets": [{"kind": "contact", "id": "plant-manager"}]} ] }
```

In the console's policy form: `NOTIFY FIRST` takes `schedule/primary`, and escalations take
`sms:300>team/ops, sms:900>contact/plant-manager` (a step without `>` keeps the old behaviour).

How a page is addressed: each person is sent the step's channel if they have an address for it; otherwise
their `preferred` channels in order; otherwise any channel they have.

## What happens when it goes wrong

Revati never lets a gap mean nobody is told:

- Nobody on call, or every target switched off or unreachable → the event's own recipient (the old
  behaviour) is paged, and the timeline says why (`oncall · fallback`, and which person or schedule was empty).
- One person cannot be reached → the others are still paged; the job retries, and a per-person idempotency
  key means a retry sends **only** to the people not yet reached.
- A policy cannot be saved pointing at a person, team or schedule that does not exist, and a person, team
  or schedule still used by another team, schedule or policy cannot be deleted (409, with where).

## Privacy and permissions

- Addresses (phone numbers, emails, device tokens) are shown **only to admins**; everyone else, and agents,
  see them masked (`••••123`). The "who is on call" answer gives names, never addresses.
- Admins manage people, teams and schedules. Operators can arrange cover. Viewers and agents can only read.

## Not done yet

- The console builds a single-layer rotation; layers, windows and fallbacks beyond that go through the API.
- No import from PagerDuty/Opsgenie, no "do not disturb" switch beyond quiet hours.
- Silences, grouping and reply-to-acknowledge are the next sub-phases (3b, 3c).

## Quiet hours

In the console: **On-call → People → Quiet hours** (admins). Days of the week can only be set through the API.

A contact can have a daily window, in their own time zone, when non-critical pages are held back:

```json
{"name": "Ann", "channels": {"sms": "+15550100"},
 "quiet_hours": {"timezone": "Europe/Berlin", "from": "22:00", "to": "07:00", "days": [1,2,3,4,5]}}
```

`days` uses 0 for Sunday; leave it out for every day. A window that crosses midnight belongs to the
day it starts on. Quiet hours never silence a page altogether: critical events go through, and so
does any page that would otherwise reach nobody. The event timeline says who was not paged and why.

## Calendar feed

In the console: **Add to calendar** on a schedule shows the address.

`GET /v1/schedules/{id}/calendar` returns an address to subscribe to from a calendar app. The feed
covers the last 7 days and the next 60, and shows names only. Anyone who has the address can read
that schedule, so treat it like a password. It stops working when the schedule is deleted or
`REVATI_JWT_SECRET` changes. It needs a secret of at least 16 characters, and
`REVATI_PUBLIC_BASE_URL` set to the address your calendar app can reach.
