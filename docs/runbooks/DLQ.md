# Runbook — Dead Letter Queue (DLQ)

**Audience:** on-call / farm operators · **Product:** Zyvor Relay  
**When:** jobs exhausted max attempts; Prometheus `RelayDLQGrowth`; console DLQ screen non-empty.

## Safety

1. Do **not** replay until you understand why the job failed (provider outage, bad payload, controller down).  
2. Replay re-enqueues the same work — Action Gateway still uses `Idempotency-Key`; verify path still needs evidence.  
3. Prefer **resolve** (mark handled) only when the physical outcome was already achieved out-of-band.

## Inspect

Console: **DLQ** screen (tenant-scoped).

API (operator JWT or OIDC session):

```bash
curl -fsS -H "Authorization: Bearer $TOKEN" \
  "$BASE/v1/dlq?limit=50"
```

Record: job id, kind, event / correlation id, last error, attempts.

## Replay

```bash
curl -fsS -X POST -H "Authorization: Bearer $TOKEN" \
  "$BASE/v1/dlq/$JOB_ID/replay"
```

Watch event timeline → notify / act / verify. Confirm no double actuation for critical `act` jobs.

## Resolve (no replay)

```bash
curl -fsS -X POST -H "Authorization: Bearer $TOKEN" \
  "$BASE/v1/dlq/$JOB_ID/resolve"
```

Use after manual confirmation that the farm state is correct and no further Relay work is needed.

## Escalation

| Symptom | Action |
|---------|--------|
| Many notify DLQ | Check SMTP/SMS/FCM providers; circuit metrics |
| Act DLQ | Check Action Gateway / FasalJet; staging vs live mode |
| Verify stuck | Check `RELAY_VERIFY_PROBE_URL` / telemetry |
| `/readyz` fail | Postgres / process — do not claim verified |

## Evidence

Note correlation IDs on the site [RELIABILITY_EVIDENCE_TEMPLATE.md](../RELIABILITY_EVIDENCE_TEMPLATE.md) when drilling Week-3 pilot.

Related: [CUSTOMER_DEPLOY.md](../CUSTOMER_DEPLOY.md) · [FASAL_PILOT_WEEKS.md](../FASAL_PILOT_WEEKS.md) · [OPERATIONAL_SLO.md](../OPERATIONAL_SLO.md)
