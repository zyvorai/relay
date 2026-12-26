# Overview

## Purpose

Control-loop integrity — metrics, attention strip, recent events, provider snapshot, one-click simulate.

## When to use it

- Operate **Overview** when your job matches this screen
- Prefer **Overview** after login if you are unsure where to start
- Confirm Health / LIVE and that JWT matches pubsub/edge if Accept never appears

## How to get there

- Screen id: `dashboard`
- Nav: **Subnav → Overview (01)**

## Operate from the console (UX)

1. Open **Overview** after sign-in.
2. Read Accepted / Attention / Verified / DLQ metric tiles.
3. Use attention chips (escalated, DLQ, awaiting ACK) to jump into filtered Events or DLQ.
4. **simulate: \<scenario\>** runs the primary enabled scenario; secondary scenario button when present.
5. Empty estate → **Set up first event type** (Onboarding) or open Simulator.
6. Scan Recent reliability events and Provider health.
7. **Empty / fail:** No events → run Simulator; API unreachable → re-login / check base URL.
8. **Success:** Metrics move after Accept; attention matches Events/DLQ.

Console is embedded at `https://<host>:<port>/` (same process as the API). Prefer `<host>` — never publish lab IPs. Full stack day-0: Revati → pubsub → edge (see website Revati stack onboarding).

## Related pages

- [Events](events.md)
- [DLQ](dlq.md)
- [Simulator](simulator.md)
- [Onboarding](../admin/onboarding.md)
- [Getting Started](../../getting-started.md)
- [Page index](../../PAGE_INDEX.md)
