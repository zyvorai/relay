# Validation results

On-prem / edge k8s stack with **Postgres pod** — 2026-08-25.

## Deployed on `sus@80.79.5.173` (k3s)

| Workload | Status |
|----------|--------|
| `postgres` (PVC + init migrations 001/002) | Running |
| `action-gateway` (hostPath binary) | Running |
| `relay` (postgres storage, wired to gateway) | Running |
| Service NodePort | `:30808` |

## E2E (`BASE=http://80.79.5.173:30808`)

| Suite | Result |
|-------|--------|
| smoke | PASS |
| reliability-matrix | PASS |
| UX API matrix (incl. reject→failed) | PASS |

Login: `demo` / `demo`

```bash
make deploy-edge-k8s H=80.79.5.173 U=sus
```

Plan: [docs/ON_PREM_EDGE_PLAN.md](docs/ON_PREM_EDGE_PLAN.md) · [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)
