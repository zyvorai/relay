# Noise control: silences, grouping, inhibition

Three ways to stop paging people for things that do not need a page, without ever losing the event.

**A suppressed event is still accepted, recorded and visible.** It gets the state `suppressed`, a tag
`suppressed_by` saying why, and a line on its timeline. What it does *not* get: a notification, an
acknowledgement timer, an escalation, or automatic approval. So a suppressed event can never run an
action by itself.

The decision is made once, when the event reaches the publish stage, in this order: **silence**, then
**inhibition**, then **grouping**. The first that applies is the reason shown.

## Silences and maintenance windows

`POST /v1/silences` (operators and admins; agents cannot) mutes matching events.

```json
{ "name": "Pump P7 swap", "reason": "replacing pump P7",
  "matchers": [{"key": "tag.site", "op": "=", "value": "north"}],
  "to": "2026-11-04T18:00:00Z" }
```

- **Matchers** select on `type`, `severity`, `source`, `tag.<name>` or `data.<name>` with `=`, `!=`, `glob`
  (a pattern such as `hvac.*`) or `!glob`. All must match. A silence needs at least one, because an empty
  list would mute everything.
- **A reason is required.** It is shown on every muted event.
- **It must end** (`to`), at most 31 days after `from` (which defaults to now). A forgotten silence cannot
  mute for ever. For recurring maintenance add `recurring` (`from`/`to` as `HH:MM`, optional `days`,
  0 = Sunday) and a `timezone`; the silence applies only inside that window each day until `to`.
- `POST /v1/silences/preview` says how many recent events a set of matchers would cover before you create
  it. `POST /v1/silences/{id}/expire` ends one now; it stays in the list as a record.
- After a silence ends, events it muted are **not** re-sent. If you still want to hear about one, use
  **Send notification again** on the event.

## Grouping repeats (and flap suppression)

Set `group_by` on a policy (for example `["type", "tag.site"]`) and optionally `group_window_seconds`
(10 to 86400, default 300).

The first event of a group pages. Later events with the same values for those keys, accepted within the
window of it, are **folded** under it: accepted and recorded, not paged. The leader's timeline names each
member. The group ends when the leader finishes (verified, failed, compensated) or when the window passes,
and the next event becomes a new leader. A firing/resolved/firing flap is therefore one page, not three.

The leader is the first event of the group by (accepted time, id), computed the same way by every worker,
so two repeats handled at the same moment still produce exactly one page.

## Inhibition

`PUT /v1/inhibitions/{id}` (admin): while an open event matches `source`, events matching `target` whose
`equal` keys have the same value on both are suppressed. "Site down" hides "sensor offline" at the same
site, but not at other sites. The rule is directional, and it lifts when the cause is no longer open.

## What goes wrong, honestly

- Suppression hides a page, so a too-broad silence or rule hides real problems. Preview first, keep
  silences short, and look at **Suppressed** in the Events filter.
- If Revati cannot read the silence or rule list, it pages. It never suppresses on a read failure.
- A group leader that is later muted by a silence the members do not match leaves its folded repeats
  unpaged. The window for this is milliseconds (leader and repeats are decided together), but it exists.
- Events are matched to policies by exact type, so grouping and silences apply to the types your policies
  list. Wildcards in policies are not supported.
- Reply-to-acknowledge (3c) and per-person quiet hours are not built.

Silences and rules are audited (who created or expired them) and visible to everyone; viewers can read them.
