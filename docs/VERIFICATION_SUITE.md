# Verification suite plan

How we prove Zyvor Relay works end-to-end — local unit → API/UX contracts → reliability matrix → remote deploy.

## Layers

| Layer | Command | What it proves |
|-------|---------|----------------|
| **L0 Lint/build** | `go vet`, `go build` relay + action-gateway | Compiles cleanly |
| **L1 Unit** | `go test ./...` | Control-loop, auth, gateway, action idempotency |
| **L2 Postgres** | `go test -tags postgres ./...` | Durable store, outbox, duplicate counter |
| **L3 Frontend** | `cd frontend && npm test` | UX state helpers (tones, filters, integrity) |
| **L4 Manifests** | k8s YAML parse | Deploy manifests are valid |
| **L5 Smoke** | `scripts/smoke.sh` | Happy path Accept→…→Verified + duplicate suppress |
| **L6 Reliability** | `scripts/reliability-matrix.sh` | Idempotency×100, notify fail, verify fail, disease-critical |
| **L7 UX API** | `scripts/ux-api-matrix.sh` | Dashboard, events, policies, providers, reject, OIDC config shape |
| **L8 Remote** | `scripts/deploy-remote.sh … --quick --build-local` | Same L5–L7 against deployed host |

Orchestrator: `scripts/verify-all.sh`  
Remote shortcut: `make verify-remote H=80.79.5.173 U=sus`

## Product lines covered

1. **Never lose an accepted event** — L1/L2 CreateEvent + outbox; L5/L6 accept path  
2. **Never double-execute critical actions** — L1 gateway/action tests; L6 idempotency  
3. **Never verified without evidence** — L1/L6 verification-failure scenario  

## UX surfaces → API checks (L7)

| Console surface | API assertions |
|-----------------|----------------|
| Shell health | `/healthz` ok, `/readyz` ready |
| Login | `/v1/auth/login` token; `/v1/auth/oidc/config` has `enabled` |
| Overview | `/v1/dashboard` has accepted_events, awaiting_ack, dlq, providers |
| Events | `/v1/events` items[]; search/filter client-side |
| Event detail | event + timeline + notifications + actions + verifications |
| Policies / Providers | `/v1/policies`, `/v1/providers` items |
| Reject | ack `decision=reject` → state `failed` |
| Simulator intake | `POST /v1/events` + duplicate |

## Remote profile

Default demo host: `sus@80.79.5.173:8080`  
Memory store, demo auth (`demo`/`demo`), locally cross-compiled `linux/amd64` binary.

## Not in this suite

Site HA Postgres failover, air-gap cert rotation, multi-site WAN partition, contractual 99.99% SLO — see [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md).

GCP/GKE chaos is **out of primary scope** (optional cloud only).
