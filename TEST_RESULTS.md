# Validation results

Validated locally on 2026-08-25:

- `go test ./...` — PASS
- `go test -tags postgres ./...` — PASS (local Postgres 14)
- `go vet ./...` — PASS
- React Native frontend `npm test` — PASS (4/4)
- Kubernetes YAML parse — PASS
- Postgres-tagged binary build — PASS
- `/healthz` liveness (no store dependency) — PASS
- `/readyz` readiness (store ping) — PASS
- `demo / demo` login — PASS
- `scripts/smoke.sh` — PASS (memory + postgres backends)
- `scripts/reliability-matrix.sh` — PASS
  - 100x idempotency key suppression
  - verification-failure never reaches verified
  - notification-failure retry path
  - full control loop smoke
- `scripts/deploy-gke.sh validate` — PASS (k8s YAML + go build; docker unavailable in environment)
- Memory store lease reclaim fix — PASS (aligned with Postgres semantics)
- OIDC/RBAC unit tests — PASS

Not executed in this environment:

- `origin repo create` / git push — account has no Origin namespace yet (requires team admin at cursor.com/codebase)
- Live GKE deploy / Artifact Registry push — requires GCP project credentials and Docker
- Live GCP Pub/Sub/FCM calls — requires customer GCP project
- `npm run web` Expo bundle — optional; utility tests pass

Run before production deployment:

```bash
make test
make test-postgres   # requires Postgres (docker compose or local)
make reliability-matrix
make deploy-validate
```
