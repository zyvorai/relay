# Verifying outcomes

An action is not successful because the gateway said 200. Revati marks an event `verified` only with **evidence**, and treats a failed or missing verification as a failure that can trigger an automatic [rollback](ROLLBACK.md).

## What verifies an action

| Mode | How | Evidence |
|---|---|---|
| **HTTP probe** (production) | Revati fetches a URL and checks the status, a JSON path or a substring | the probe's status, matched value and a body snippet |
| **Several signals** | Several probes that must reach a quorum, optionally holding for a stability window | every signal, passed/needed counts |
| **Operator** | Actions → *Mark verified* / *Record failure*, or `POST /v1/actions/{id}/verify` | who, and any evidence they attach |
| **Demo** | A delay-based synthetic check, **PoV only** | synthetic |

## Event fields

Set on the event's `data`:

```json
{
  "verification_probes": [
    { "url": "http://valve-a/state", "json_path": "$.state", "expect": "open" },
    { "url": "http://flow-meter/zone/A4", "json_path": "$.flowing", "expect": "true" },
    { "url": "http://pressure/line2", "expect": "ok" }
  ],
  "verification_quorum": "majority",
  "verification_stable_seconds": 30
}
```

- **`verification_probe`** (one probe, string URL or object) and `REVATI_VERIFY_PROBE_URL` (tenant default) keep working unchanged.
- **`verification_probes`**: up to 5. Each is a probe object or a bare URL string. They run concurrently and every result is recorded, including the ones that disagree.
- **`verification_quorum`**: how many must agree: `all` (default), `majority` (more than half), `any`, or a number from 1 to the count. One failed sensor then does not fail a good outcome, and one stuck sensor cannot pass a bad one.
- **`verification_stable_seconds`**: after the signals first agree, Revati waits this long and checks again; only if they still agree is the outcome verified. If they stopped agreeing it is recorded as a **failed verification** straight away, with when they first agreed, so a valve that drifts back is caught and rolled back instead of being called a success. Up to 24 hours.

An invalid plan (more than 5 probes, a quorum nobody can reach, a bad stability value) is not ignored: it behaves as a verification that cannot succeed, so it is retried, then recorded as failed with the reason as evidence. Probe URLs come from event data, so only let trusted sources set them (see the note below).

## Deadline

A policy can set `verify_deadline_seconds` (5 to 604800; Policies → *Verification deadline*). If the action's outcome is still unverified that long after it executed, the verification counts as **failed**: rollback if one is configured, otherwise the event fails. This is the safety net for manual verification (an event that would otherwise sit in `action_executed` forever) and for probes that never answer. A deadline that finds the event already verified, failed or rolling back does nothing.

## Failure paths, in one place

Every one of these records a `failed` verification with evidence, then rolls back if a rollback is defined, else fails the event:

1. an operator records a failure;
2. automatic verification used all its attempts (including an invalid plan);
3. signals agreed and then stopped agreeing inside the stability window;
4. the deadline passed with no verified outcome.

## A note on probe URLs

`verification_probes[].url` and `verification_probe.url` are fetched **by the Revati server**. An event source that can set them can make Revati request any address it can reach. Today that is protected only by who may send events (roles and API keys, [SECURITY.md](SECURITY.md)). Give ingest keys only to sources you trust, or prefer the tenant default `REVATI_VERIFY_PROBE_URL`. An allow-list of probe hosts is a sensible next hardening step.
