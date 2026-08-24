# Reliability test plan

## Must-pass before a production claim

### Event durability
- Repeat the same event idempotency key 100 times and observe one logical event.
- Kill the API after acceptance and before worker execution; work remains pending.
- Restart workers while jobs are leased; expired leases are reclaimed.

### Notification
- Return 5xx from FCM/SMS adapters; retry with backoff.
- Exhaust attempts and surface a DLQ audit entry.
- Confirm that provider acceptance never marks the user as acknowledged.
- Escalate an unacknowledged critical event to the next configured channel.

### Action safety
- Retry the same action intent and observe one action identity.
- Drop the HTTP response after the downstream controller executes; retry with the same Idempotency-Key and require the Action Gateway to return the first result rather than execute twice.
- Never mark an action verified based only on an HTTP 2xx from the controller.

### Kubernetes
- Delete a Relay pod during an active workflow.
- Drain a node under the PDB.
- Roll the deployment with maxUnavailable=0.
- Test zonal scheduling with topology spread.
- Temporarily deny external HTTPS and observe recoverable provider failures.

### GCP
- Revoke Pub/Sub publish permission and observe durable retry/DLQ behavior.
- Disable FCM access and observe fallback/escalation.
- Interrupt Cloud SQL connectivity; API must fail closed rather than acknowledge an event it cannot persist.
