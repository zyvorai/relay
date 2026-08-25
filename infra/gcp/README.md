# GCP bootstrap

This Terraform creates the Relay Pub/Sub topics, Artifact Registry repository, optional Cloud SQL Postgres, Secret Manager secrets, and a GKE runtime service account linked through Workload Identity Federation.

## Prerequisites

- GCP project with billing enabled
- Existing GKE cluster in the same region as Cloud SQL (recommended: private GKE with Workload Identity enabled)
- VPC network with private service access for Cloud SQL (default VPC works for PoV)
- `gcloud` authenticated and Application Default Credentials configured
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

Set `enable_cloud_sql=false` if you already have a managed Postgres instance.

## Post-apply steps

1. Apply the SQL schema to Cloud SQL (via Cloud SQL Auth Proxy or a migration job):
   ```bash
   psql "$DATABASE_URL" -f ../../backend/migrations/001_init.sql
   psql "$DATABASE_URL" -f ../../backend/migrations/002_outbox_inbox.sql
   ```
2. Replace placeholders in `../../k8s/configmap.yaml` and `../../k8s/serviceaccount.yaml` with Terraform outputs.
3. Configure External Secrets or Secret Manager CSI to mount:
   - `relay-database-url`
   - `relay-jwt-secret`
4. Build and push the production image:
   ```bash
   ../../scripts/deploy-gke.sh build-push
   ```
5. Deploy manifests:
   ```bash
   ../../scripts/deploy-gke.sh apply
   ```
6. Run live smoke:
   ```bash
   BASE=https://relay.example.com ../../scripts/smoke.sh
   ```

## IAM notes

- The runtime service account receives Pub/Sub publish, FCM admin (HTTP v1 send path), Secret Manager accessor, and Artifact Registry reader roles.
- Reduce `roles/firebasecloudmessaging.admin` to a custom least-privilege role if organizational policy requires it.

## GKE requirements

- Kubernetes >= 1.27
- Workload Identity enabled on the cluster
- NetworkPolicy support (Calico or GKE Dataplane V2)
- Prometheus scraping or Google Managed Prometheus for `/metrics`
