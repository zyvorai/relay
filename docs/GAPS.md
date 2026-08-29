# Remaining gaps

**Repo engineering for self-serve / remote customer config: complete.**
**Multi-tenancy (registry, per-tenant dispatch isolation, superadmin, category-scoped deploy/purge, admin audit trail): complete.** See [MULTI_TENANCY.md](MULTI_TENANCY.md).
**Zyvor reference lab production posture: signed off** — [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) · [TEST_RESULTS.md](../TEST_RESULTS.md).

See [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md).

## Tracked but not built (deliberately deferred)

Found during a gap audit after the multi-tenancy work; not built because they're materially larger/more invasive than the audit-trail and CI fixes that shipped alongside this list. Re-check this list before assuming any of these exist.

| Gap | Why it matters | Why deferred |
|-----|------------------|----------------|
| Token revocation / blocklist | `logout()` only clears client-side state — a JWT stays valid server-side for its full 12h TTL even after logout, and a leaked token can't be revoked early | Needs a design decision: short-TTL access token + refresh token, vs. a server-side denylist store |
| Rate limiting | No throttling anywhere — login attempts, event ingestion, tenant creation are all unlimited | Needs a policy decision on limits and backend (in-memory token bucket vs. shared store for multi-replica) |
| Frontend test coverage for this session's features | `frontend/tests/*.test.mjs` only covers pure display-formatting helpers; `api/client.js`, `AppContext.js`, and the Tenants/Categories purge flows are untested | Sizable standalone effort; own follow-up pass |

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

## Out of scope by design (not gaps)

- **Multi-tenant OIDC** — one IdP per process; redirect URIs are pre-registered per client so a tenant can't be inferred pre-login. See [MULTI_TENANCY.md](MULTI_TENANCY.md).
- **Per-tenant backup/restore** — `ATLAS_STORAGE.md` backs up the whole Postgres volume, not one Relay tenant independently.
- **Fasal/farm-branded demo-simulator content** (`internal/demo/seed.go`) — not tenant-aware or generalized per sensor kind; running it against a tenant whose Settings don't match (e.g. no `farm-controller` action target) will correctly fail, not silently misfire.

## Out of claim

Contractual SLAs · Jet credentials in this repo · HA Postgres as default · AgentOps
