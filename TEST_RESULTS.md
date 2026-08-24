# Validation results

Validated in the build environment on 2026-08-24:

- `go test ./...` — PASS
- `go vet ./...` — PASS
- React Native/Expo JavaScript JSX parse via TypeScript `--allowJs --jsx react --noResolve` — PASS
- `npm test` for frontend reliability utilities — PASS (4/4)
- Kubernetes YAML parse with PyYAML — PASS
- Go service compile — PASS
- Runtime `/healthz` — PASS
- `demo / demo` login — PASS
- Authenticated dashboard API — PASS
- End-to-end `scripts/smoke.sh` — PASS
  - create critical event
  - provider notification workflow
  - approve action
  - execute action
  - verification reaches `verified`
  - duplicate event suppressed

Not executed in this isolated environment:

- `npm install` / actual Expo bundle, because the container does not have outbound npm network access.
- PostgreSQL tagged build, because pgx is intentionally an external dependency and the container cannot reach the Go module proxy. The default dependency-free demo build is fully tested; run `go mod tidy && go test -tags postgres ./...` in a networked build environment before production deployment.
- Live GCP Pub/Sub/FCM calls, because no customer GCP credentials/project are available. The adapters use the documented HTTP endpoints and GKE metadata-token model.
