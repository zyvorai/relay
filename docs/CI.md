# CI, releases and the self-hosted runner

Everything runs on one self-hosted GitHub Actions runner (GitHub-hosted runners could
not start on this account). Workflows live in `.github/workflows/`.

| Workflow | Runs on | What it does |
|---|---|---|
| `ci.yml` | push to `main`, PRs (skips site-only changes) | `backend` (vet, tests, postgres tests), `frontend` (unit tests), `e2e-api` (smoke + reliability + UX API matrices), `e2e-ui` (browser tests), `k8s-yaml` |
| `site.yml` | site changes | unit tests, build with leak guard and size budgets, html-validate, Lighthouse CI |
| `release.yml` | `v*` tag, or manual dry run | tests, build, images, GitHub Release — see [DEPLOYMENT.md](DEPLOYMENT.md#releases) |
| Dependabot Updates | weekly (Mon), run by GitHub | grouped update PRs for Go, npm and Actions (`.github/dependabot.yml`). Expo and React Native majors are ignored on purpose. These jobs run on GitHub-hosted runners, not ours; at last check they were queued and had not started |

## Browser e2e (`e2e-ui`)

`make e2e-ui` (or `scripts/e2e-ui.sh`) exports the console, builds the relay, starts an
in-memory relay that serves it on `E2E_UI_PORT` (default 18756) and runs the Playwright
suite in `e2e/` against Chrome. No browser is downloaded: `CHROME_PATH` is used if set
(the runner sets it), otherwise the installed stable Chrome.

It covers sign-in, events search/detail/export, the Actions screen, the Settings
environment panel and DLQ bulk actions. The DLQ queue is stubbed because a real job only
reaches the DLQ after the full retry backoff; those tests prove the UI's calls, not the
backend DLQ flow. `SKIP_BUILD=1` reuses the last console export.

## The runner host

- Host `dev` (`sus@212.8.248.187`), runner `dev-relay-ci`, label `relay-ci`, service
  `actions.runner.zyvorai-relay.dev-relay-ci.service`.
- Runs as the unprivileged `gha-runner` user (no sudo, no docker group) with rootless
  podman (`docker` is a podman shim). The host is shared and runs k3s and other runners,
  so jobs use unusual ports (e2e-api 18755, e2e-ui 18756, Postgres on a dynamic port) and
  keep scratch files in `$RUNNER_TEMP`.
- Chrome for Lighthouse and e2e is installed under `gha-runner`'s home and exposed as
  `CHROME_PATH` in the runner's `.env`.

### Scratch cleanup

CI leaves about 1–1.4 GB behind (workspace, tool and action caches, Go/pip/npm caches).
`/usr/local/sbin/gha-runner-cleanup.sh` clears it; a systemd timer
(`gha-runner-cleanup.timer`) runs it Sundays at about 04:30.

- It skips if a job is running or the scratch space is under 1 GB (`THRESH_MB`).
- Otherwise it stops the runner, deletes only its eight explicit paths, and restarts it.
- It never touches the runner install, Chrome or the podman image store.
- Force a run: `ssh sus@212.8.248.187 'sudo THRESH_MB=0 /usr/local/sbin/gha-runner-cleanup.sh'`.
- History: `journalctl -t gha-runner-cleanup`.

Images built by release dry runs stay in the podman store (`podman images` as `gha-runner`).

### Health check

`make runner-health` (needs `gh` and ssh access) is read-only. It checks that the runner
is online, the latest CI on `main` is green, and on the host the service state, disk usage
(warn 90%, fail 95%) and cleanup timer. It exits 1 on any failure. It is not scheduled.
