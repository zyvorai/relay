# Reliability Evidence — customer site template

Copy this file per pilot farm / edge site. Fill after chaos runs.  
**Operational proof only** — not a contractual SLO.

Lab reference (already filled for PoV): [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md)  
Runbook: `scripts/chaos-evidence.sh` · Checklist: [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md)

> Zyvor Relay does **not** claim contractual 99.99% availability.

## Run metadata

| Field | Value |
|-------|-------|
| Date (UTC) | |
| Site / farm | |
| Environment | customer edge (TLS + OIDC) |
| Build / commit | |
| Relay base URL | https:// |
| Storage | postgres |
| Tester | |

## Scenarios (E1–E7 required)

| ID | Scenario | Pass? | Correlation ID(s) | Notes |
|----|----------|-------|-------------------|-------|
| E1 | Process kill during notify; job recovers | | | |
| E2 | Duplicate accept same idempotency_key | | | |
| E3 | Reject → stays `failed` (no action) | | | |
| E4 | Approve → act → verify (telemetry probe) | | | Must use real verify probe, not demo delay |
| E5 | ACK timeout → escalation → `escalated` | | | |
| E6 | Action gateway / controller timeout + retry | | | |
| E7 | Outbox publish failure + backoff retry | | | Prefer postgres + outbox |

Optional follow-ups (k3s / HA sites):

| ID | Scenario | Pass? | Notes |
|----|----------|-------|-------|
| E8 | Postgres restart mid-accept | | |
| E9 | Multi-replica worker lease (no double execute) | | |
| E10 | Notify provider outage + circuit open | | |

```bash
# Prefer trusted CA; RELAY_TLS_INSECURE=1 only for lab
BASE=https://relay.example.farm ./scripts/chaos-evidence.sh
# Hard E1 with supervised restart:
# RELAY_SSH=user@edge-host BASE=https://… ./scripts/chaos-evidence.sh
```

## Gates

- [ ] L0 unit tests green (or CI green for this build)
- [ ] L1–L3 smoke / matrix / UX API on this site
- [ ] `/readyz` ready under load
- [ ] DLQ inspect / replay exercised ([runbooks/DLQ.md](runbooks/DLQ.md))
- [ ] Real notify providers (not mocks) if claiming P1 ops
- [ ] Prometheus rules loaded ([k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml))
- [ ] Postgres backup drill ([scripts/postgres-pvc-backup-example.sh](../scripts/postgres-pvc-backup-example.sh)) — RPO/RTO: ____ / ____

## Sign-off

| Role | Name | Date |
|------|------|------|
| Operator | | |
| Engineer | | |
| Customer sponsor | | |

Related: [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) · [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md)
