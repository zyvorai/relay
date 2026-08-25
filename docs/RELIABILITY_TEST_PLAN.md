# Reliability test plan

Automated layers: [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) (`make verify` / `make verify-remote`).  
Deployment model: [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md).

## Must-pass before production edge claim

### Event durability
- Idempotency key ×100 → one logical event *(reliability-matrix)*
- Kill API after accept before worker; work remains pending
- Lease reclaim after worker restart *(unit + live edge restart)*

### Notification
- Provider 5xx → retry / DLQ *(matrix notification-failure)*
- Provider accept ≠ human ACK
- Escalation after ACK timeout *(unit)*

### Action safety
- Same intent retried → one side effect via Action Gateway store
- Never `verified` on HTTP 2xx alone *(matrix verification-failure)*

### On-prem / edge infrastructure
- Restart edge VM / container mid-workflow; jobs resume
- Postgres restart (compose or local); `/readyz` fails closed until store healthy
- Private Kubernetes rolling update with `maxUnavailable: 0`
- Single-node edge schedule (topology ScheduleAnyway)
- Disconnect notify webhooks; observe durable retry without data loss

### Optional cloud only
- Pub/Sub / FCM permission revoke — only if those adapters are enabled
