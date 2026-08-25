# GCP bootstrap (optional — not default)

> **Zyvor Relay defaults to on-prem and edge.** Use this Terraform only if a customer explicitly requires GCP Pub/Sub, FCM, or GKE.  
> Primary path: [docs/ON_PREM_EDGE_PLAN.md](../../docs/ON_PREM_EDGE_PLAN.md) and [docs/DEPLOYMENT.md](../../docs/DEPLOYMENT.md).

This Terraform creates Pub/Sub topics, Artifact Registry, optional Cloud SQL, Secret Manager secrets, and a GKE runtime SA with Workload Identity — for optional cloud deployments only.

## Prerequisites

- GCP project with billing (optional cloud customers only)
- Existing GKE cluster with Workload Identity (if using GKE)
- Terraform >= 1.5

## Apply

```bash
cd infra/gcp
terraform init
terraform apply \
  -var project_id=my-gcp-project \
  -var region=asia-south1 \
  -var jwt_secret="$(openssl rand -base64 48)"
```

## Post-apply

1. Apply SQL migrations `001` and `002`.
2. Prefer on-prem image builds via `scripts/deploy-k8s.sh`; use `scripts/deploy-gke.sh build-push` only for Artifact Registry.
3. Leave cloud env vars unset on edge hosts that should stay air-gapped.
