# Payload schemas

A policy can carry an optional **payload schema**. When an event matches the policy, its `data` must satisfy the schema or Revati rejects the event with `422` and a list of what is wrong. Nothing is stored, so there is nothing to retry or dead-letter; the sender fixes the payload and resends (the same `idempotency_key` is fine, because a rejected event is never recorded).

Use it to stop malformed sensor or webhook payloads at the door instead of discovering them in a notification template or an action gateway.

## Setting one

In the console: **Policies → New policy / Edit**, field *Payload schema*. Leave it blank for no validation; clearing it removes an existing schema. Over the API, send `payload_schema` on `PUT /v1/policies/{id}`; omitting it removes the schema.

```json
{
  "type": "object",
  "required": ["zone", "moisture"],
  "additionalProperties": false,
  "properties": {
    "zone": { "type": "string", "pattern": "^[A-Z][0-9]+$" },
    "moisture": { "type": "number", "minimum": 0, "maximum": 100 },
    "mode": { "enum": ["auto", "manual"] }
  }
}
```

A rejected event returns:

```json
{
  "error": "payload does not match the schema of policy \"irrigation\": data.zone: must match pattern \"^[A-Z][0-9]+$\"; ...",
  "policy_id": "irrigation",
  "violations": ["data.zone: must match pattern \"^[A-Z][0-9]+$\"", "data.moisture: must be <= 100"]
}
```

At most 20 violations are listed. Paths start at `data`, for example `data.tags[1]`.

## What is supported

A deliberately small subset of JSON Schema, implemented in `backend/internal/jsonschema` with no external dependency:

| Keyword | Notes |
|---|---|
| `type` | `string`, `number`, `integer`, `boolean`, `object`, `array`, `null`, or a list of them |
| `required`, `properties` | objects |
| `additionalProperties` | `true` or `false` only (not a schema) |
| `enum`, `const` | numbers compare by value (`1` equals `1.0`) |
| `minimum`, `maximum`, `exclusiveMinimum`, `exclusiveMaximum` | numbers |
| `minLength`, `maxLength`, `pattern` | length counts characters; patterns use Go's RE2 engine, so matching is linear-time and cannot be made to hang |
| `items`, `minItems`, `maxItems` | `items` takes a single schema |
| `title`, `description`, `default`, `examples`, `$comment` | accepted and ignored |

**Anything else is refused when you save the policy** (`400 invalid payload_schema: ...` naming the keyword), for example `$ref`, `oneOf`, `allOf`, `format`, `patternProperties`. Ignoring a keyword silently would let a policy claim a check it does not perform. Limits: 64 KB per schema, 16 levels of nesting, 512 characters per pattern.

## Behaviour to know about

- **Which policy:** the first enabled policy that matches the event's type and severity, the same one that decides notification and escalation. Events with no matching policy are not validated.
- **Where it applies:** every way an event enters: `POST /v1/events`, the simulator, and Pub/Sub push. For Pub/Sub the rejection is `400`; Pub/Sub then redeliver according to the subscription's retry policy, so give the subscription a dead-letter topic.
- **Edits take effect immediately** and apply only to events accepted afterwards. Stored events are not re-checked.
- **A stored schema that stops compiling does not block ingestion.** It is logged (`policy payload schema is invalid`) and the event is accepted unvalidated, because losing an accepted event is worse than accepting a loose one. This can only happen if the database row was edited by hand; the API refuses invalid schemas.
