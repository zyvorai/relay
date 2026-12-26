# Getting Started with Zyvor Revati

Full stack (Revati → pubsub → edge → first Accept/Act): use the public **Revati stack day-0 onboarding** guide (`/docs/revati-stack-onboarding`) when configuring companions together.

## What you need

| Requirement | Notes |
|-------------|--------|
| Revati process | TLS listen commonly **`:8443`** or **`:18080`** (`REVATI_ADDR` / `REVATI_PORT`) |
| Console | Embedded at `https://<host>:<port>/` — same binary as the API |
| Auth | Demo (`REVATI_DEMO=true`) or OIDC; share login JWT with pubsub/edge |
| Optional | relay-pubsub Action Gateway · relay-edge stamp/sims |

## 1. Open the console

1. Browse to `https://<host>:<port>/` (accept self-signed TLS once if needed).
2. Confirm `/healthz` (or product health) responds.
3. Sign in — **Demo sign in** → username `demo` → **Continue** → password `demo` → **Sign In** when demo mode is on, or **Continue with SSO** when OIDC is configured.

## 2. Orient yourself (UX)

| Area | Job |
|------|-----|
| **Overview** | Metrics, attention, simulate |
| **Events** | Ledger + five-stage rail |
| **DLQ** | Replay / resolve failed jobs |
| **Categories / Policies** | Reliability contracts |
| **Providers** | Notify/bus health |
| **Simulator** | Inject Accept without production traffic |
| **Settings** | Act targets, notify, verify, OIDC (admin) |
| **Onboarding** | First policy + scenario (admin) |
| **Tenants** | Superadmin registry only |

Shell: sidebar nav · CONTROL LOOP · ATTENTION · TopBar ⌘K search · theme toggle · black Terminal chrome (ANSI green).

## 3. First Accept checklist

1. JWT from login matches `REVATI_AUTH_TOKEN` on pubsub and edge.
2. For Act: `REVATI_ACTION_TARGETS` points at a reachable pubsub `/v1/actions` (or Settings act targets).
3. `REVATI_TLS_INSECURE=1` when calling self-signed HTTPS action targets.
4. From **Simulator**, **Run scenario** (or Accept custom event) and watch **Events**.

## 4. First Approve → Act → Verify

1. Open an event that requires approval.
2. **Approve & execute** on Event detail.
3. Confirm action intent reaches the gateway; wait for **Verified**.

## Next steps

- [Using the Dashboard](using-the-dashboard.md)
- [Admin basics](admin-basics.md)
- [Page guides](pages/README.md)
- [Workflows](workflows.md)
