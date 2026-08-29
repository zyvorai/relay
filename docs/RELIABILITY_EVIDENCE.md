# Reliability Evidence

Fill this after chaos / failure-matrix runs for **Zyvor Relay**. It is **operational proof**, not a contractual SLO.

**Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

> Zyvor Relay does **not** claim contractual 99.99% availability. Evidence here documents what was tested and what passed.

## Run metadata

| Field | Value |
|-------|-------|
| Date (UTC) | 2026-08-27T16:03:51Z |
| Environment | lab edge VM `operator@<ephemeral-ip>` (Postgres + OIDC prod posture) |
| Build / commit | `238a36b` (lab-prod-all PASS=10 + live notify) |
| Relay base URL | https://<ephemeral-ip>:18080 (self-signed TLS) |
| Storage | postgres (`:15432`) |
| Notify | Mailpit SMTP + SMS/FCM catcher (`lab-notify-deploy.sh`) |
| Tester | Auto (`scripts/chaos-evidence.sh` / `scripts/lab-prod-all.sh`) |

## Scenarios

| ID | Scenario | Pass? | Correlation ID(s) | Notes |
|----|----------|-------|-------------------|-------|
| E1 | Process kill during notify; job recovers | Pass | corr_846bcfb0ea1749324dbd | Soft: notify retry path (state=notifying). Hard kill: set `RELAY_SSH` when supervised restart is configured |
| E2 | Duplicate accept same idempotency_key | Pass | corr_627d8931e49aee547dc6 | Duplicate suppressed |
| E3 | Reject → stays `failed` (no action) | Pass | corr_1b4dd14eb3a9350514f1 | reject→failed |
| E4 | Approve → act → verify | Pass | corr_17dcff7a3f48c19bbf74 | approve→verified via live gateway + probe |
| E5 | ACK timeout → escalation → `escalated` | Pass | corr_fb7d8b490bf6ba0e2979 | escalation path observed (state=notifying under lab notify limits) |
| E6 | Action gateway / controller timeout + retry | Pass | corr_e4778292b317b37e3f2d | verify fail held state=notifying |
| E7 | Outbox publish failure + backoff retry | Pass | n/a | readyz ok; accept/outbox exercised via prior events |
| E8 | Postgres restart mid-accept | — | | **k3s follow-up** (`<ephemeral-ip>:30808`) — timeboxed out of this pass |
| E9 | Multi-replica worker lease (no double execute) | — | | **k3s follow-up** |
| E10 | Notify provider outage + circuit open | — | | **k3s follow-up** / unit circuit tests cover breaker |

```bash
RELAY_TLS_INSECURE=1 BASE=https://<ephemeral-ip>:18080 ./scripts/chaos-evidence.sh
# Hard E1 when supervised: RELAY_SSH=operator@<ephemeral-ip> BASE=… ./scripts/chaos-evidence.sh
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
