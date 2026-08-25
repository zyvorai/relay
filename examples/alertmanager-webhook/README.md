# Alertmanager → Zyvor Relay Accept

Maps Prometheus Alertmanager (or Grafana OnCall webhook-compatible) alerts into Relay events so paging tools feed the control loop without replacing Act→Verify.

```text
Alertmanager / OnCall ──POST /webhook──► this adapter ──POST /v1/events──► Relay Accept
                                                                              │
                                                                              ▼
                                                                    Notify → Ack → Act → Verify
```

## Run

```bash
export RELAY_BASE_URL=http://127.0.0.1:8080
export RELAY_TOKEN=$(curl -fsS -X POST "$RELAY_BASE_URL/v1/auth/login" \
  -H 'content-type: application/json' -d '{"username":"demo","password":"demo"}' | python3 -c 'import json,sys;print(json.load(sys.stdin)["token"])')
export LISTEN_ADDR=:9099

cd examples/alertmanager-webhook && go run .
```

Alertmanager `receivers` snippet:

```yaml
receivers:
  - name: zyvor-relay
    webhook_configs:
      - url: 'http://alertmanager-webhook:9099/webhook'
        send_resolved: true
```

## Mapping

| Alertmanager field | Relay event |
|--------------------|-------------|
| `alerts[].fingerprint` / labels hash | `idempotency_key` |
| `alerts[].labels.alertname` | `type` (prefixed `alert.`) |
| `alerts[].labels.severity` or `status` | `severity` |
| `alerts[].annotations.summary` | `data.body` / source |
| `status=resolved` | Advisory-style info event (no act); firing → critical when severity missing |

## Tests

```bash
cd examples/alertmanager-webhook && go test ./...
```

See [docs/COMPARISON.md](../../docs/COMPARISON.md).
