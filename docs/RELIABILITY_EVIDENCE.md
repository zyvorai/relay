# Reliability Evidence

Fill this after chaos / failure-matrix runs for **Zyvor Relay**. It is **operational proof**, not a contractual SLO.

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

> Zyvor Relay does **not** claim contractual 99.99% availability. Evidence here documents what was tested and what passed.

## Run metadata

| Field | Value |
|-------|-------|
| Date (UTC) | |
| Environment | local / compose / k3s / other |
| Build / commit | |
| Relay base URL | |
| Storage | memory / postgres |
| Tester | |

## Scenarios

| ID | Scenario | Pass? | Correlation ID(s) | Notes |
|----|----------|-------|-------------------|-------|
| E1 | Process kill during notify; job recovers | | | |
| E2 | Duplicate accept same idempotency_key | | | |
| E3 | Reject → stays `failed` (no action) | | | |
| E4 | Approve → act → verify | | | |
| E5 | ACK timeout → escalation → `escalated` | | | |
| E6 | Action gateway / controller timeout + retry | | | |
| E7 | Outbox publish failure + backoff retry | | | |
| E8 | Postgres restart mid-accept | | | |
| E9 | Multi-replica worker lease (no double execute) | | | |
| E10 | Notify provider outage + circuit open | | | |

## Gates (copy from VERIFICATION_SUITE)

- [ ] L0 unit tests green  
- [ ] L1–L3 smoke / matrix / UX API  
- [ ] Chrome / browser harness ALL PASS (if applicable)  
- [ ] `/readyz` ready under load  
- [ ] DLQ inspect / replay exercised  

## Sign-off

| Role | Name | Date |
|------|------|------|
| Operator | | |
| Engineer | | |

Related: [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) · [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [ARCHITECTURE.md](ARCHITECTURE.md)
