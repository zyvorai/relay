# CI and releases

Everything runs on GitHub-hosted runners. Do not attach a self-hosted runner to this
repository: it is public, so a pull request from a fork could run code on it.
Workflows live in `.github/workflows/`.

| Workflow | Runs on | What it does |
|---|---|---|
| `ci.yml` | push to `main`, PRs (skips site-only changes) | `backend` (vet, tests, postgres tests), `frontend` (unit tests), `e2e-api` (smoke + reliability + UX API matrices), `e2e-ui` (browser tests), `k8s-yaml` |
| `site.yml` | site changes | unit tests, build with leak guard and size budgets, html-validate, Lighthouse CI |
| `release.yml` | `v*` tag, or manual dry run | tests, build, images, GitHub Release — see [DEPLOYMENT.md](DEPLOYMENT.md#releases) |
| Dependabot Updates | weekly (Mon), run by GitHub | grouped update PRs for Go, npm and Actions (`.github/dependabot.yml`). Expo and React Native majors are ignored on purpose |

## Browser e2e (`e2e-ui`)

`make e2e-ui` (or `scripts/e2e-ui.sh`) exports the console, builds the revati, starts an
in-memory revati that serves it on `E2E_UI_PORT` (default 18756) and runs the Playwright
suite in `e2e/` against Chrome. No browser is downloaded: `CHROME_PATH` is used if set, otherwise the installed stable Chrome.

It covers sign-in, events search/detail/export, the Actions screen, the Settings
environment panel and DLQ bulk actions. The DLQ queue is stubbed because a real job only
reaches the DLQ after the full retry backoff; those tests prove the UI's calls, not the
backend DLQ flow. `SKIP_BUILD=1` reuses the last console export.
