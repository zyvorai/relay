# Security: auth, token revocation, rate limiting

## Auth model

Revati issues its own lightweight JWT (HMAC-SHA256, `backend/internal/auth/auth.go`) — no external IdP is required, though OIDC can be layered on for real production identity (see [MULTI_TENANCY.md](MULTI_TENANCY.md#roles) for the role model: `viewer`/`operator`/`admin`/`super_admin`). Every issued token carries a unique `jti` claim (12 random bytes, hex-encoded) alongside `sub`/`tenant`/`role`/`exp`.

## Token revocation

`POST /v1/auth/logout` (any authenticated session, no extra permission) revokes the caller's own current token immediately by recording its `jti` in a blocklist — `store.Store.RevokeToken(ctx, jti, expiresAt)` — rather than leaving it valid until its 12h TTL naturally expires. `httpapi`'s `authn` middleware checks `IsTokenRevoked` on every request after signature/expiry verification passes.

- The blocklist entry is keyed by `jti` with the token's own expiry, so it can be dropped once that time passes — no separate cleanup job needed (memory store lazily evicts on read; Postgres opportunistically deletes expired rows on every `RevokeToken` call).
- A blank `jti` (the demo-token bypass's synthetic `Claims`, never issued via `Auth.Issue`) is never revocable — there's no real token to look up.
- The revocation check fails **open** on a store error (logged, but the request proceeds) — an infra hiccup in the revocation-check backend shouldn't lock out every authenticated session process-wide. This is asymmetric with the tenant-status check in the same middleware, which fails **closed** (a `GetTenant` error denies the request) — a deliberate choice, since tenant-status protects data isolation while revocation is a secondary, best-effort control on top of a token whose primary signature/expiry check already passed.
- Frontend: `AppContext.logout()` fires `api.logout()` best-effort (captures the still-live token before it's cleared locally) — a network failure there never blocks the local logout.

This does not cover a still-live-but-compromised token that was never explicitly logged out (e.g. leaked via XSS or a stolen device) — there's no "revoke all sessions for this user" or automatic anomaly-based revocation. That's a larger feature than what shipped here.

## API keys

Machine clients (sensor gateways, Alertmanager, scripts) should use an API key instead of a 12h login token. Admins create them under **Settings → API keys** or with `POST /v1/api-keys`; send them as `Authorization: Bearer zrk_…` like any token.

- A key belongs to one tenant and carries one role (`viewer`, `operator` or `admin`; never `super_admin`). It can do exactly what that role can do.
- Format `zrk_<id>_<secret>`: the 8-character id is public, the secret is 32 random bytes. Only the SHA-256 of the secret is stored, and the full key is shown **once**, at creation. Lost keys cannot be recovered; revoke and create a new one.
- Optional expiry (`expires_in_days`, up to 3650; 0 = never). Revocation (`DELETE /v1/api-keys/{id}`) takes effect on the next request. Purging or deleting a tenant removes its keys; a purged tenant's keys stop working.
- Keys cannot create, list or revoke keys: a leaked key cannot mint others. Those endpoints need an interactive admin session.
- Create and revoke are written to the admin audit trail (never the secret). Requests made with a key are attributed to `key:<name>`. `last_used_at` is updated at most every five minutes.
- Every authentication failure (unknown id, wrong secret, revoked, expired) returns the same `401`.
- Limits: 50 active keys per tenant. Not yet covered: per-key rate limits (the per-tenant event limit still applies), per-key IP allow-lists and key rotation helpers.

## Rate limiting

`internal/ratelimit` is a simple in-memory, per-key, fixed-window limiter — abuse prevention, not a precise rate contract, and **per-process only** (state resets on restart, not shared across replicas; a multi-replica deployment wanting a hard shared limit needs a shared backend like Redis instead).

| Route | Key | Default limit | Configurable |
|---|---|---|---|
| `POST /v1/auth/login` | client IP (`X-Forwarded-For` first hop, else `RemoteAddr`) | 10/min | `REVATI_LOGIN_RATE_LIMIT` |
| `POST /v1/events` | tenant | 300/min | `REVATI_EVENT_RATE_LIMIT` |
| `GET /v1/events/export` | tenant | 6/min | not configurable — a full export is heavy |
| `PUT /v1/tenants/{id}` | actor (superadmin username) | 20/min | not configurable — superadmin-only, low-risk actor pool |

A limited request gets `429 {"error": "rate limit exceeded, try again shortly"}`. `clientIP`'s `X-Forwarded-For` trust is an abuse-prevention heuristic, not an identity boundary — Revati is typically deployed behind a trusted reverse proxy/ingress; without one, a client can spoof the header (it just defeats its own rate limit, not another client's).

Other routes (e.g. category apply/purge, Settings PUT) aren't rate-limited yet — extend by wrapping the handler with `rateLimited(handler, limiter, keyFunc)` following the same pattern in `httpapi/server.go`.
