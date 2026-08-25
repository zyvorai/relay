# Naming

| Surface | Name | Notes |
|---------|------|--------|
| **Product** | **Zyvor Relay** | Customer-facing; suite page `/zyvor-relay` |
| **GitHub repo** | [`zyvorai/relay`](https://github.com/zyvorai/relay) | Org `zyvorai`; no `zyvor-` repo prefix |
| **Go module** | `github.com/zyvorai/relay/backend` | Import path for the control plane |
| **Helm chart / image label** | `zyvor-relay` | Chart under `deploy/helm/zyvor-relay/` |
| **Kubernetes namespace** | `zyvor-relay` | On-prem / k3s installs |
| **Default remote deploy dir** | `~/.deployments/zyvor-relay-enterprise` | Historical path on edge hosts; safe to leave |

Do **not** rename the product to plain “Relay” in customer docs — always **Zyvor Relay**.  
Do **not** use `hypersdk/…` or `zyvorai/zyvor-relay` in links — those are obsolete.
