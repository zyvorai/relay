# Use cases

Start the [quickstart](../../README.md#quickstart), then run any script, or `./run-all.sh`.
They use the demo sign-in and need `curl` and `python3`.

| Script | Situation |
|--------|-----------|
| `01-pump.sh` | A pump or irrigation command that must be approved, run once and checked |
| `02-offline-site.sh` | A remote site that loses its link (needs Go) |
| `03-alertmanager.sh` | Alertmanager or Grafana alerts that must be acknowledged |
| `04-ai-agent.sh` | An AI agent that proposes, and a person who approves |
| `05-aws-iot-events.sh` | Moving detector models off AWS IoT Events (needs Go) |

`01` and `04` use the demo controller and a simulated check. Real equipment needs an adapter
that follows the [Action Gateway contract](../../docs/ACTION_GATEWAY_CONTRACT.md).
