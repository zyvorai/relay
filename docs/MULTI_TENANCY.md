# Multi-tenancy

Relay is a genuinely multi-tenant server: one process can serve many tenants at once, with data and live dispatch (action targets, notify channels, verify probe, Forge decisions) fully isolated between them. This replaced the earlier single-tenant-per-process model, where the only way to switch tenants was to change `RELAY_TENANT` and restart.

## Tenant registry

A `Tenant` is a lightweight registry row — metadata only, not a copy of that tenant's config:

```go
type Tenant struct {
	ID, Name, Description string
	Status     string // "active" | "purged"
	Builtin    bool
	TemplateID string
	CreatedAt, UpdatedAt time.Time
}
```

Every tenant-scoped store table/map (`events`, `policies`, `categories`, `scenarios`, `settings`, `jobs`, `outbox`, `inbox`, `audits`, `acks`, `notifications`, `actions`, `verifications`, `counters`) was already keyed by `tenant_id` before this feature shipped — the registry adds bookkeeping and lifecycle (add/modify/purge/delete) on top, it did not require any data-model migration.

On boot, `cmd/relay/main.go` auto-registers the process's own `RELAY_TENANT` if it isn't already in the registry, so existing single-tenant deployments keep working with zero manual migration step.

## Per-tenant live dispatch

Before this feature, several runtime objects were shared, process-wide singletons even though the process served (or could serve) more than one tenant conceptually:

| Component | Was | Now |
|---|---|---|
| `action.HTTPExecutor` | one `Targets map[string]string` | `map[tenant]map[key]url` |
| `notify.WebhookProvider` (sms/whatsapp) | one URL | `map[tenant]url` |
| `notify.SMTPProvider` | one `SMTPConfig` | `map[tenant]SMTPConfig` |
| `notify.SlackProvider` / `TeamsProvider` / `NtfyProvider` | one URL | `map[tenant]url` |
| `service.Service.Decisions` (Forge) | one client | `map[tenant]forge.Decisions` |
| `service.Service.VerifyProbeURL` | one URL | `map[tenant]url` |

Each is looked up by the record's own `TenantID` at send/execute time. This closed a real bug: previously, whichever tenant last saved Settings silently overwrote the live action-target/notify/verify config for **every** tenant's event processing.

`notify.FCMProvider` (push) and OIDC config stay process-wide by design — one Firebase project and one IdP per deployment is the normal shape, and OIDC in particular can't route by tenant pre-login (redirect URIs are pre-registered per client). Storage backend, TLS, listen address, and worker pool sizes also stay process-wide — these genuinely can't vary within one process.

`SettingsController.Get`/`Put`/`EnvFile`/`LoadAndApply` all take an explicit `tenant` parameter now. At boot, `LoadAndApply` applies every registered tenant's settings (not just the process's own), so a tenant's dispatch config is live immediately on startup, not only after someone next visits its Settings screen.

## Roles

A new `RoleSuperAdmin` sits above `RoleAdmin`, with exactly one permission: `PermManageTenants`. It is a platform-level role, not scoped to any tenant — a superadmin JWT carries `tenant: ""`. Regular tenant admins (via demo login or that tenant's own OIDC admin group) cannot list, purge, or delete tenants.

Superadmin is granted via `RELAY_SUPERADMIN_USER` / `RELAY_SUPERADMIN_PASSWORD` env vars, checked first in the `login` handler before any per-tenant credential check. Leave them unset to disable the superadmin account entirely.

## Login

`POST /v1/auth/login` now accepts an optional `tenant` field:

```json
{"username": "demo", "password": "demo", "tenant": "acme"}
```

Resolution order: superadmin credentials (if configured) → the named tenant's demo credentials → 401. Omitting `tenant` falls back to the process's own `RELAY_TENANT`, so existing API callers and older frontend builds keep working unchanged. `s.authn` additionally rejects any JWT (including cached ones) whose tenant claim no longer resolves to an active, non-purged tenant — so a stale token survives neither a purge-then-recreate nor a delete.

## Tenant CRUD API

All four endpoints require `PermManageTenants` (superadmin only):

| Verb | Path | Effect |
|---|---|---|
| `GET` | `/v1/tenants` | List registered tenants + available built-in templates |
| `PUT` | `/v1/tenants/{id}` | Create or modify. `id` must match `[a-z0-9-]{2,40}` and not be a reserved word (`default`, `system`, `admin`). |
| `POST` | `/v1/tenants/{id}/purge` | Wipe all of the tenant's data (events, policies, categories, settings, …) but keep the registry row. |
| `DELETE` | `/v1/tenants/{id}` | Purge + remove the registry row entirely. |

Purge and delete both require the request body `{"confirm": "<id>"}` matching the path id — cheap protection against an accidental bare curl or click. Neither can be called against the caller's own active session tenant (`400 "switch tenant before purging/deleting it"`).

### Built-in templates

`PUT /v1/tenants/{id}` with `template_id` set to `demo` or `sensors` (see `catalog.BuiltinTenants()`) additionally provisions, once, at creation:

1. Starter `TenantSettings{Demo: true, DemoUser: "demo", DemoPassword: <randomly generated>}`.
2. The built-in category catalog (`catalog.SeedIfEmpty`) — same generic Farm/Firewater/Remote Edge/Fleet categories every tenant gets.

The generated demo password is returned **once**, in the `PUT` response body (`demo_password`), at creation time — Settings masks it forever after, so this is the only chance to see it. There is currently no template that scopes provisioning (or purge) to a single sensor family/category rather than the whole tenant — see the note below.

## Purge does not touch the demo/simulator seed data package

`internal/demo/seed.go` ships a fixed, hardcoded set of "Fasal" / "farm-controller" branded simulator scenarios and sample events (`irrigation.required`, `"Fasal Demo Farm / Zone A4"`, etc.), gated behind `RELAY_DEMO` and independent of which tenant is active. This is Go code, not per-tenant data — purging a tenant does not and cannot change it. Running that simulator content against a tenant whose Settings don't configure a `farm-controller` action target (e.g. a `sensors`-template tenant using `firewater-controller` instead) will correctly fail with `unknown action target "farm-controller"` — that failure is the action-target guard working as intended, not a purge leak.

**Known gap:** the simulator/demo-seed package (`internal/demo/seed.go`) was written for the original single-tenant Fasal proof-of-value and still hardcodes Fasal-branded scenario content — it has not been generalized per sensor kind (fire/water/edge/fleet). That's separate from category deploy/purge below, which *is* sensor-kind-scoped and generic.

## Verified against real Postgres, not just memory store

The full multi-tenancy path — tenant CRUD, per-tenant data + dispatch isolation, category-scoped purge, admin audit trail, token revocation, rate limiting — is exercised by `scripts/multi-tenancy-test.sh` (L14, see [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md)) and has been run to completion against a real Postgres instance (all 10 steps passing), not only the memory store used by most local/CI testing and the current lab deployment.

## Category-scoped deploy and purge (sensor kinds)

A Category (see [UX.md](UX.md#categories)) already *is* the "sensor kind" template — Farm, Firewater, Remote Edge, and Fleet ship built-in, each bundling a Policy + action target + (where applicable) a relay-edge family. **Apply** (`POST /v1/categories/{id}/apply`) is the deploy step: upserts the Policy, wires the action target into Settings, and best-effort seeds/enables the relay-edge family.

**Purge** (`POST /v1/categories/{id}/purge`, `{"confirm": "<id>"}`) reverses that for one category only, leaving every other category and the rest of the tenant untouched:

1. Deletes the category's Policy.
2. Deletes every event matching that policy's event types, plus every job/outbox/audit/ack/notification/action/verification row that references them (`store.DeleteEventsByType` — same idempotency-key cleanup discipline as `PurgeTenantData`, just scoped to a set of event types instead of a whole tenant).
3. Best-effort disables the relay-edge family (`POST {relay-edge}/v1/{family}/config {"publish":false}`) if one is configured.

The category itself is **not** deleted by purge (only by the separate `DELETE /v1/categories/{id}`, and only for custom, non-builtin categories) — a built-in category stays applyable again immediately after a purge.

## Admin action audit trail

Tenant create/modify, purge, and delete; category apply and purge; and Settings changes all write a durable `domain.AdminAuditEntry{TenantID, Actor, Action, Target, At, Details}` row — `Action` is one of `tenant.create`, `tenant.modify`, `tenant.purge`, `tenant.delete`, `category.apply`, `category.purge`, `settings.put`. This is separate from the per-event `Timeline`/`AuditEntry` (keyed by `event_id`) — admin actions don't necessarily touch one event.

The write is **best-effort**: a failure is logged server-side but never fails the request that triggered it (`Server.logAdminAudit` in `httpapi/server.go`). Entries are never wiped by `PurgeTenantData`/`DeleteTenant` — the record that a tenant *was* purged or deleted must survive the purge itself.

`GET /v1/admin-audit?tenant=<id>` (superadmin-only, `PermManageTenants`) retrieves the log, newest first; omit `?tenant=` to see all tenants at once. There is currently no dedicated frontend viewer for this — it's curl/API-only, a UI is a follow-up if wanted.

## Frontend

A superadmin session's nav collapses to a single **Tenants** screen (`frontend/src/screens/TenantsScreen.js`) — see [UX.md](UX.md#tenants). Each tenant card has **Edit** (rename/re-describe an existing tenant inline — the id is fixed once created, since `PUT /v1/tenants/{id}` treats a changed id as a different tenant), **Purge data**, and **Delete**. `LoginScreen` gained an optional Tenant field. `AppContext.refresh()` branches on `session.role === 'super_admin'`: it fetches only the tenant registry instead of the tenant-scoped dashboard/events/policies/etc, and skips the SSE event stream entirely (superadmin has no `events:read` permission and no tenant to scope it to).
