# Revati stack day-0 onboarding

One checklist for a customer site: bring up **Zyvor Revati**, then **relay-pubsub**, then **relay-edge**, prove **Accept → Act**. Forge is optional and not required here.

**→ [Revati docs](/docs/zyvor-revati)** · **[pubsub](/docs/relay-pubsub)** · **[edge](/docs/relay-edge)** · **[Stack without Forge](/blog/revati-stack-without-forge)**

## Order of work

```text
1. Revati     listen + login → copy JWT
2. pubsub    GATEWAY → Revati URL + same JWT + Action Gateway
3. edge      wire peers by host URL → Lab Store→Send→Receive
4. Prove     Accept on Revati · Act reaches /v1/actions
```

Any peer may run on a **different host**. Use reachable host URLs everywhere. Laptop `127.0.0.1` is only valid for processes on that same machine.

## Typical ports (lab)

| Service | Port | Open |
|---------|------|------|
| Zyvor Revati | `:8443` or `:18080` | Console `/` |
| relay-pubsub gateway | `:8081` | Pub/Sub + `/v1/actions` |
| relay-pubsub console | `:8082` | Ops UI |
| relay-edge | `:18086` | `/ui/` |

## 1. Configure Zyvor Revati

1. Deploy Revati (binary, Compose, or Helm). Set listen (`REVATI_ADDR` / `REVATI_PORT`) and TLS cert/key.
2. PoV: `REVATI_DEMO=true` and sign in (`demo` / `demo`). Production: OIDC.
3. Copy the **Bearer JWT** from login — pubsub and edge must use the same token (`REVATI_AUTH_TOKEN`).
4. For farm Act, set action targets to the **pubsub host**:

   ```bash
   REVATI_ACTION_TARGETS=farm-controller=https://<pubsub-host>:8081/v1/actions,...
   REVATI_TLS_INSECURE=1   # self-signed lab HTTPS only
   ```

5. Open the console → **Events** (empty is fine). Confirm health.

Details: [Revati Getting Started](/docs/zyvor-revati-manual/getting-started) · [Admin basics](/docs/zyvor-revati-manual/admin-basics)

## 2. Configure relay-pubsub

1. Deploy the gateway with:

   | Variable | Value |
   |----------|--------|
   | `REVATI_BACKEND` | `revati-events` |
   | `REVATI_BASE_URL` | `https://<revati-host>:8443` (or `:18080`) |
   | `REVATI_AUTH_TOKEN` | Same JWT as Revati login |
   | `REVATI_TLS_INSECURE` | `1` for self-signed Revati |

2. Deploy the console (`deploy-console-remote`). `GATEWAY_UPSTREAM` is usually `https://127.0.0.1:8081` **on the console host** when gateway is co-located.
3. Open `https://<host>:8082/` — accept the cert — complete **Get started** (or Skip). Status should show **Connected**.
4. After every Revati restart, re-login and **re-sync** `REVATI_AUTH_TOKEN` on the gateway.

Details: [pubsub Getting Started](/docs/relay-pubsub-manual/getting-started) · [Admin basics](/docs/relay-pubsub-manual/admin-basics)

## 3. Configure relay-edge

1. Open `https://<edge-host>:18086/ui/` and follow **Get started**: Health → Auth → Wire publish → Probe → Lab.
2. In **Configure**:

   | Field | Typical value |
   |-------|----------------|
   | `gateway_base_url` | `https://<pubsub-host>:8081` (preferred) |
   | `revati_base_url` | Only if gateway is empty (direct publish) |
   | JWT | Same token as pubsub |
   | TLS insecure | On for lab self-signed |

3. **Save** → **Probe**. Run Lab **Store → Send → Receive**.
4. Do not paste laptop `127.0.0.1` for Revati or pubsub when those services run elsewhere.

Details: [edge Getting Started](/docs/relay-edge-manual/getting-started) · [Admin basics](/docs/relay-edge-manual/admin-basics)

## 4. Prove Accept and Act

| Check | Where | Expect |
|-------|--------|--------|
| Publish stamped event | edge Lab or sim Seed+Publish | HTTP 2xx |
| Accept | Revati **Events** | State `accepted` (then notify / ack as policy requires) |
| Act | Revati action target → pubsub `/v1/actions` | Action `executed` |
| Inventory | pubsub console **Stored** | Rows after successful publishes |

Full remote e2e from a workstation (set host URLs, not loopback):

```bash
BASE=https://<revati-host>:8443 \
GATEWAY=https://<pubsub-host>:8081 \
EDGE=https://<edge-host>:18086 \
./scripts/e2e-stack.sh
```

Target: farm Accept 10/10 and Act 5/5, plus firewater / remote-edge / fleet paths.

## After day-0

| Need | Go to |
|------|-------|
| Screen-by-screen Revati | [zyvor-revati-manual](/docs/zyvor-revati-manual) |
| Console panes (Generate / Demo / Stored) | [relay-pubsub-manual](/docs/relay-pubsub-manual) |
| Sims (firewater, fleet, …) | [relay-edge-manual](/docs/relay-edge-manual) |
| Critical farm / advisory workflows | [Revati workflows](/docs/zyvor-revati-manual/workflows) |
| Why Forge is optional | [Blog: stack without Forge](/blog/revati-stack-without-forge) |

**Customer-owned only:** IdP registration, real CA TLS, farm/API keys, and notify vendors (SMTP/SMS/FCM).
