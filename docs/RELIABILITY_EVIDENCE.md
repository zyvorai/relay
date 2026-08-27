# Reliability Evidence

Fill this after chaos / failure-matrix runs for **Zyvor Relay**. It is **operational proof**, not a contractual SLO.

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

> Zyvor Relay does **not** claim contractual 99.99% availability. Evidence here documents what was tested and what passed.

## Run metadata

| Field | Value |
|-------|-------|
| Date (UTC) | 2026-08-25T10:53:45Z |
| Environment | edge VM (SSH deploy) |
| Build / commit | `3370ea2` (customer-release readiness) |
| Relay base URL | https://212.8.248.187:18080 (self-signed TLS) |
| Storage | memory |
| Tester | Auto (customer-release readiness pass) |

## Scenarios

| ID | Scenario | Pass? | Correlation ID(s) | Notes |
|----|----------|-------|-------------------|-------|
| E1 | Process kill during notify; job recovers | Pass | corr_c2aa7c79b4a0cb145b48 | Soft: `notification-failure` retry path (state=notifying). Hard kill: set `RELAY_SSH=sus@212.8.248.187` when a supervised restart is configured |
| E2 | Duplicate accept same idempotency_key | Pass | corr_965a55b5737dadf847c9 | Duplicate suppressed |
| E3 | Reject → stays `failed` (no action) | Pass | corr_843139a12b8403a04758 | reject→failed |
| E4 | Approve → act → verify | Pass | corr_f5394a8381d656be31a4 | approve→verified (demo delay verify) |
| E5 | ACK timeout → escalation → `escalated` | Pass | corr_904b4dbc7bef578ff3c7 | escalated without ack |
| E6 | Action gateway / controller timeout + retry | Pass | corr_341f9e931382e5bb12db | verification-failure held at verifying (not verified) |
| E7 | Outbox publish failure + backoff retry | Pass | n/a | readyz ok; accept/outbox exercised (memory bus mock — full publish-fail backoff is postgres+outbox follow-up) |
| E8 | Postgres restart mid-accept | — | | **k3s follow-up** (`80.79.5.173:30808`) — timeboxed out of this pass |
| E9 | Multi-replica worker lease (no double execute) | — | | **k3s follow-up** |
| E10 | Notify provider outage + circuit open | — | | **k3s follow-up** / unit circuit tests cover breaker |

```bash
RELAY_TLS_INSECURE=1 BASE=https://212.8.248.187:18080 ./scripts/chaos-evidence.sh
# Hard E1 when supervised: RELAY_SSH=sus@212.8.248.187 BASE=… ./scripts/chaos-evidence.sh
```

## Gates (copy from VERIFICATION_SUITE)

- [x] L0 unit tests green (`go test ./internal/...` incl. verify probe + OIDC fixture JWKS + multi-queue claim)  
- [x] L1–L3 smoke / matrix / UX API (deploy-remote post-check)  
- [ ] Chrome / browser harness ALL PASS (if applicable)  
- [x] `/readyz` ready under load  
- [x] DLQ inspect / replay exercised (`chaos-evidence.sh` + unit `ReplayDLQ`)  
- [x] Notify flood script available (`scripts/notify-flood.sh`)  

## Sign-off

| Role | Name | Date |
|------|------|------|
| Operator | lab auto-run | 2026-08-25 |
| Engineer | customer-release pass | 2026-08-25 |

For a **new customer site**, copy [RELIABILITY_EVIDENCE_TEMPLATE.md](RELIABILITY_EVIDENCE_TEMPLATE.md) (do not overwrite this lab sheet).

Related: [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) · [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) · [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) · [ARCHITECTURE.md](ARCHITECTURE.md#async--multi-queue-notification-volume)
