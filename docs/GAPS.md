# Remaining gaps

**Repo engineering for self-serve / remote customer config: complete.**  
**Zyvor reference lab production posture: signed off** — [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · [TEST_RESULTS.md](../TEST_RESULTS.md).

See [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md).

## Not missing product code

Customer-owned only (they configure via Settings + their IT):

| Item | Owner |
|------|--------|
| OIDC client + groups | Customer IdP admin |
| Trusted TLS certs (real CA) | Customer PKI / cert-manager |
| FasalJet / farm API keys | Customer |
| Production SMTP/SMS/FCM vendor accounts | Customer (lab uses Mailpit + catcher stubs) |
| Chaos evidence sign-off on **their** edge | Customer ops |
| Atlas cluster (optional PVC) | Customer storage team |

## Lab vs customer notify

| Env | Notify |
|-----|--------|
| PoV (`RELAY_DEMO=true`) | In-process mocks |
| Zyvor lab `212` | Mailpit SMTP + SMS webhook + FCM stub — `scripts/lab-notify-deploy.sh` |
| Customer production | Real vendor endpoints in Settings / env |

## Lab Act / Verify / gateway (done without customer secrets)

| Piece | Lab |
|-------|-----|
| Act target | fasaljet-adapter stub `:18091` — `scripts/lab-fasaljet-deploy.sh` |
| Verify probe | `http://127.0.0.1:18091/v1/telemetry/A4` — `scripts/lab-wire-act-verify.sh` |
| Gateway auth | `GATEWAY_AUTH_TOKEN` in `/tmp/lab-gateway.token` |
| Live FasalJet API | Still customer Week-2 (`FASALJET_MODE=live`) |

## Out of claim

Contractual SLAs · Jet credentials in this repo · HA Postgres as default · AgentOps
