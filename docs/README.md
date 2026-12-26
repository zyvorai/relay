# Docs index

**Product:** Zyvor Revati · **Repo:** [zyvorai/zyvor-revati](https://github.com/zyvorai/zyvor-revati)

| Document | Purpose |
|----------|---------|
| [CUSTOMER_HANDOFF.md](CUSTOMER_HANDOFF.md) | Remote-only customer config (no Zyvor site visit) |
| [MULTI_TENANCY.md](MULTI_TENANCY.md) | Tenant registry, per-tenant dispatch isolation, superadmin, category-scoped deploy/purge |
| [SECURITY.md](SECURITY.md) | Auth model, token revocation, rate limiting |
| [COMPARISON.md](COMPARISON.md) | Revati vs OnCall / Temporal / IoT open-source neighbors |
| [brand/](brand/) | Downloadable Zyvor logos (PNG / WebP / SVG favicon) |
| [DEPLOYMENT.md](DEPLOYMENT.md) | How to run local, SSH edge, Compose, k3s · lab prod + notify |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Control loop, topologies, async multi-queue workers |
| [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) | Customer P0/P1 checklist |
| [../config/lab-fasal-demo.env.example](../config/lab-fasal-demo.env.example) | Zyvor 212 lab env template |
| [../infra/gcp/README.md](../infra/gcp/README.md) | Optional cloud (not default) |
| [../README.md](../README.md) | Project overview |
| [LICENSE_HEADERS.md](LICENSE_HEADERS.md) | SPDX headers on source files |

Product lines: never lose an accepted event; never double-execute critical actions; never mark verified without evidence.

## Which policy applies

A policy's `event_types` can be exact names, prefixes such as `pump.*`, or `*`. An exact name wins
over a prefix, a longer prefix over a shorter one, and a prefix over `*`. Ties go to the policy
whose name sorts first.
