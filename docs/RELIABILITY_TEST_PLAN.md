# Reliability test plan

**Zyvor Relay** · [zyvorai/relay](https://github.com/zyvorai/relay) · [NAMING.md](NAMING.md)

Automated layers: [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md)  
(`make verify` · `make verify-remote` · `make deploy-edge-k8s` · `scripts/fasal-scenarios.sh`).

Deployment model: [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md).

## Already covered by automation

| Concern | Where |
|---------|--------|
| Idempotency key ×100 | reliability-matrix (L6/L9) |
| Happy path → verified | smoke (L5/L8/L9) |
| Provider notify failure / retry path | matrix notification-failure |
| Notify flood (accept stays fast; backlog drains) | `scripts/notify-flood.sh` |
| Never verified without evidence | matrix verification-failure |
| Reject → failed (terminal) | UX API matrix + store terminal guard |
| Postgres durability + gateway wire | deploy-edge-k8s (L9) |

## Must-pass before production edge claim

### Event durability
- Kill API after accept before worker; work remains pending  
- Lease reclaim after worker/pod restart *(unit + live k3s restart)*  

### Notification
- Exhaust attempts → DLQ audit  
- Provider accept ≠ human ACK  
- Escalation after ACK timeout *(unit)*  
- Multi-queue: slow channel must not block `execute_action` / `auto_verify` *(kind-filtered worker pools)*  
- Per-channel notify jobs isolate provider failures  
- Bulk advisory flood: Accept latency flat; `relay_jobs_pending` drains (`notify-flood.sh`)  

### Action safety
- Same intent retried → one side effect via Action Gateway store  
- Ambiguous HTTP timeout → gateway returns first result  

### On-prem / edge infrastructure
- Restart edge VM / pod mid-workflow; jobs resume  
- Postgres pod restart; `/readyz` fails closed until store healthy  
- Private Kubernetes rolling update (`maxUnavailable: 0`)  
- Single-node schedule (topology `ScheduleAnyway`)  
- Disconnect notify webhooks; durable retry without data loss  
- PVC backup / restore drill for farm sites — example: `scripts/postgres-pvc-backup-example.sh`  

### Optional cloud only
- Pub/Sub / FCM permission revoke — only if those adapters are enabled  
