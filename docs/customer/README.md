# Zyvor Relay — Customer Documentation

**Zyvor Relay** is the on-prem reliability control plane: **Accept → Notify → Ack → Act → Verify**. The operator console is embedded in the Go binary and served at `/` on the same port as the API.

| You want to… | Open |
|--------------|------|
| Configure Relay + pubsub + edge (day-0) | Public docs: `/docs/relay-stack-onboarding` |
| Log in and first Accept | [Getting Started](getting-started.md) |
| Learn the shell | [Using the Dashboard](using-the-dashboard.md) |
| Screen-by-screen UX | [Page-by-page guides](pages/README.md) |
| Look up any screen | [Complete page index](PAGE_INDEX.md) |
| Deploy, ports, Act targets | [Admin basics](admin-basics.md) |
| Critical vs advisory jobs | [Common workflows](workflows.md) |

Companions: **relay-pubsub** (Pub/Sub + Action Gateway) · **relay-edge** (stamp + sims). Day-0 stack order lives on the public docs site under Relay stack onboarding.

## Printable PDFs

```bash
set -a; source scripts/customer-docs/product.env; set +a
node scripts/customer-docs/build-customer-pdfs.mjs
```

Output lands in [`pdf/`](pdf/).

## Suite at a glance

```text
  relay-edge  →  stamp + publish
  relay-pubsub →  Pub/Sub + /v1/actions
  Relay       →  Accept → Notify → Ack → Act → Verify
  Console     →  https://<host>:<port>/  (embedded)
```

Use reachable `<host>` URLs everywhere — never publish lab IPs.
