# Operational SLIs / SLO (non-contractual)

**Zyvor Relay does not offer a contractual availability SLO** (including 99.99%).  
This document defines **operational objectives** for operators: what we measure, target burn rates, and how to react. Not a warranty, MSA attachment, or sales guarantee.

## SLIs (service level indicators)

| SLI | Signal | Good event |
|-----|--------|------------|
| Accept availability | `relay_accept_total` vs HTTP 5xx on Accept | Accept returns 2xx for valid events |
| Notify success | `1 - rate(notify_failures) / rate(job notify ok)` | Provider accepts notification |
| Control-loop completion | events reaching `verified` or terminal `failed`/`escalated` without stuck `notifying` > N min | Terminal state reached |
| Action safety | duplicate Action Gateway executions | Exactly-once side effect per Idempotency-Key |
| Verify honesty | `verified` only after probe/evidence | Probe fail ≠ verified |
| Ready | `/readyz` | Store healthy |

Prometheus: `/metrics` · alerts: [k8s/prometheus-rules.yaml](../k8s/prometheus-rules.yaml).

## Operational objectives (30-day rolling, lab/site)

| Objective | Target | Notes |
|-----------|--------|-------|
| Accept success (valid traffic) | ≥ 99.9% | Excludes client 4xx |
| Notify provider accept | ≥ 99% | With backoff/DLQ; not “human ack” |
| Stuck non-terminal < 15m | ≥ 99% of events | Escalate/DLQ otherwise |
| False `verified` | **0** | Hard product law |
| Double-execute critical act | **0** | Hard product law |

These are **ops goals** for capacity and alerting — not contractual SLOs.

## Error budget (ops practice)

1. Pick Accept + Notify objectives above.  
2. Page on burn: `RelayNotifyJobBacklog`, `RelayDLQGrowth`, `RelayReadyzDown`.  
3. Freeze risky changes when budget exhausted (site policy).  

## What we still do not claim

- Multi-region / multi-AZ contractual uptime  
- Financial remedies for downtime  
- 99.99% availability in customer contracts  

HA Postgres example (site-level): [k8s/ha/](../k8s/ha/).  
Release honesty: [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md).
