# Docs index

**Product:** Zyvor Relay · **Repo:** [zyvorai/relay](https://github.com/zyvorai/relay) · **Names:** [NAMING.md](NAMING.md)

| Document | Purpose |
|----------|---------|
| [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md) | Remote-only customer config (no Zyvor site visit) |
| [UX_SETTINGS.md](UX_SETTINGS.md) | All operator-facing knobs via admin Settings |
| [MULTI_TENANCY.md](MULTI_TENANCY.md) | Tenant registry, per-tenant dispatch isolation, superadmin, category-scoped deploy/purge |
| [SECURITY.md](SECURITY.md) | Auth model, token revocation, rate limiting |
| [GAPS.md](GAPS.md) | Customer-owned secrets only — repo engineering complete |
| [COMPARISON.md](COMPARISON.md) | Relay vs OnCall / Temporal / IoT open-source neighbors |
| [CUSTOMER_RELEASE.md](CUSTOMER_RELEASE.md) | PoV · Lab Production Posture · Customer Production Ready |
| [brand/](brand/) | Downloadable Zyvor logos (PNG / WebP / SVG favicon) |
| [NAMING.md](NAMING.md) | Product vs GitHub vs k8s naming |
| [FASAL_ACCOMMODATION.md](FASAL_ACCOMMODATION.md) | How Relay accommodates fasal.co (plan + scenarios) |
| [presentations/fasal/](presentations/fasal/) | **Colorful Fasal decks** (edge stack + control loop PDFs) |
| [FASAL_ACCOMMODATION.pdf](FASAL_ACCOMMODATION.pdf) | Alias of control-loop presentation PDF |
| [ON_PREM_EDGE_PLAN.md](ON_PREM_EDGE_PLAN.md) | Primary deployment strategy |
| [DEPLOYMENT.md](DEPLOYMENT.md) | How to run local, SSH edge, Compose, k3s · lab prod + notify |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Control loop, topologies, async multi-queue workers |
| [UX.md](UX.md) | Operator console — Apple.com blue primary CTAs, iPhone 17 finish secondary buttons, screen contracts |
| [VERIFICATION_SUITE.md](VERIFICATION_SUITE.md) | L0–L13 + lab-prod-all test plan |
| [RELIABILITY_EVIDENCE.md](RELIABILITY_EVIDENCE.md) | Chaos evidence checklist (lab filled) |
| [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) | Production hardening gates |
| [PRODUCT_CHECKLIST.md](PRODUCT_CHECKLIST.md) | Feature completion status |
| [../TEST_RESULTS.md](../TEST_RESULTS.md) | Latest pass/fail record (lab PASS=10) |
| [FASAL_PUBSUB_GATEWAY.md](FASAL_PUBSUB_GATEWAY.md) | On-prem Pub/Sub gateway (OSS: [relay-pubsub](https://github.com/zyvorai/relay-pubsub)) |
| [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) | Customer P0/P1 checklist |
| [../config/lab-fasal-demo.env.example](../config/lab-fasal-demo.env.example) | Zyvor 212 lab env template |
| [../infra/gcp/README.md](../infra/gcp/README.md) | Optional cloud (not default) |
| [../README.md](../README.md) | Project overview |
| [LICENSE_HEADERS.md](LICENSE_HEADERS.md) | Apache-2.0 SPDX on source files |

Product lines: never lose an accepted event; never double-execute critical actions; never mark verified without evidence.
