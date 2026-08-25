# Validation results

**Zyvor Relay** · Repo: [zyvorai/relay](https://github.com/zyvorai/relay) · Naming: [docs/NAMING.md](docs/NAMING.md)

On-prem / edge — see [docs/ON_PREM_EDGE_PLAN.md](docs/ON_PREM_EDGE_PLAN.md).  
Fasal accommodation: [docs/FASAL_ACCOMMODATION.md](docs/FASAL_ACCOMMODATION.md) · PDF: [docs/FASAL_ACCOMMODATION.pdf](docs/FASAL_ACCOMMODATION.pdf)

## L10 Fasal scenarios — 2026-08-25

Host: `sus@212.8.248.187:18080` · tenant `fasal-demo`

| Suite | Result |
|-------|--------|
| `scripts/fasal-scenarios.sh` | **PASS** (0 skipped) |
| notification-failure | PASS → notifying |
| verification-failure | PASS → not verified |
| escalate no-ack | PASS fcm→sms→email |
| irrigation / disease / fertigation / soil / pump | PASS → verifying |
| spray / frost / crop / weather advisories | PASS → notifying |

```bash
BASE=http://212.8.248.187:18080 ./scripts/fasal-scenarios.sh
```

## k3s full stack (Postgres pod) — 2026-08-25

Host: `sus@80.79.5.173` · namespace `zyvor-relay` · API **http://80.79.5.173:30808**

| Workload | Status |
|----------|--------|
| postgres (PVC + migrations 001/002) | Running |
| action-gateway | Running |
| relay (`RELAY_STORAGE=postgres`, wired to gateway) | Running |

| Suite (`BASE=http://80.79.5.173:30808`) | Result |
|------------------------------------------|--------|
| smoke | PASS |
| reliability-matrix | PASS |
| UX API matrix (incl. reject→failed) | PASS |

Login: `demo` / `demo`

```bash
make deploy-edge-k8s H=80.79.5.173 U=sus
```

## Local / SSH layers

| Layer | Result |
|-------|--------|
| L0–L7 `make verify` | PASS (prior run) |
| L8 `deploy-remote` memory | PASS (`212.8.248.187:18080`) |
| L9 k3s Postgres stack | PASS (above) |
| L10 Fasal scenarios | PASS (above) |

Plan: [docs/VERIFICATION_SUITE.md](docs/VERIFICATION_SUITE.md)  
Not a contractual SLO — [docs/RELIABILITY_TEST_PLAN.md](docs/RELIABILITY_TEST_PLAN.md).
