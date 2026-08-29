# Zyvor Relay — Customer Documentation

**Zyvor Relay** is the on-prem reliability control plane: **Accept → Notify → Ack → Act → Verify**. The operator console is embedded in the Go binary and served at `/` on the same port as the API.

| You want to… | Open |
|--------------|------|
| Configure Relay + pubsub + edge (day-0) | [Relay stack day-0 onboarding](https://zyvor.dev/docs/relay-stack-onboarding) |
| Log in and first Accept | [Getting Started](getting-started.md) |
| Learn the shell | [Using the Dashboard](using-the-dashboard.md) |
| Screen-by-screen UX | [Page-by-page guides](pages/README.md) |
| Look up any screen | [Complete page index](PAGE_INDEX.md) |
| Deploy, ports, Act targets | [Admin basics](admin-basics.md) |
| Critical vs advisory jobs | [Common workflows](workflows.md) |

Companions: **relay-pubsub** (Pub/Sub + Action Gateway) · **relay-edge** (stamp + sims).

## Printable PDFs

```bash
node scripts/customer-docs/build-customer-pdfs.mjs
```

Output lands in [`pdf/`](pdf/):

- `Zyvor-Relay-Customer-README.pdf`
- `Zyvor-Relay-Getting-Started.pdf`
- `Zyvor-Relay-Page-by-Page.pdf`
- `Zyvor-Relay-Admin-Basics.pdf`
- `Zyvor-Relay-Stack-Day0.pdf`

## Suite at a glance

```text
  relay-edge  →  stamp + publish
  relay-pubsub →  Pub/Sub + /v1/actions
  Relay       →  Accept → Notify → Ack → Act → Verify
  Console     →  https://<host>:<port>/  (embedded)
```

Use reachable `<host>` URLs everywhere — never publish lab IPs.
