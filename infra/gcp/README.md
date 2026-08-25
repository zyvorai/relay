# GCP bootstrap (optional — not default)

> **Zyvor Relay defaults to on-prem and edge** (SSH binary, Docker Compose, or k3s with a Postgres pod).  
> Use this directory only if a customer explicitly requires GCP Pub/Sub, FCM, or GKE.  
> Primary docs: [docs/ON_PREM_EDGE_PLAN.md](../../docs/ON_PREM_EDGE_PLAN.md) · [docs/DEPLOYMENT.md](../../docs/DEPLOYMENT.md).

This Terraform can create Pub/Sub topics, Artifact Registry, optional Cloud SQL, Secret Manager secrets, and a GKE runtime SA with Workload Identity — for optional cloud deployments only.

## Prefer instead

```bash
make deploy-edge-k8s H=<host> U=<user>   # Postgres + gateway + Relay on k3s
make deploy-remote H=<host> U=<user>     # single binary on a VM
docker compose --profile postgres up -d
```

## Apply (optional cloud customers only)

```bash
cd infra/gcp
terraform init
terraform apply \
  -var project_id=my-gcp-project \
  -var region=asia-south1 \
  -var jwt_secret="$(openssl rand -base64 48)"
```

Post-apply: run SQL migrations `001` and `002`; prefer `scripts/deploy-k8s.sh` for private registries. Leave cloud env vars unset on air-gapped edge hosts.
