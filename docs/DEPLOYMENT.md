# GKE deployment guide

This document covers deploying Zyvor Relay to GKE when a GCP project is available.

## Prerequisites checklist

- [ ] GCP project with billing
- [ ] GKE cluster (>= 1.27) with Workload Identity enabled
- [ ] VPC with private service access for Cloud SQL
- [ ] Firebase project for FCM HTTP v1
- [ ] `gcloud`, `kubectl`, `terraform`, and `docker` installed locally
- [ ] Origin namespace or GitHub remote for image CI (optional)

## 1. Terraform bootstrap

```bash
cd infra/gcp
terraform init
terraform apply \
  -var project_id=YOUR_PROJECT \
  -var region=asia-south1 \
  -var jwt_secret="$(openssl rand -base64 48)"
```

Outputs include: runtime service account, Pub/Sub topics, Artifact Registry URL, Cloud SQL connection, Secret Manager secret IDs.

## 2. Database migration

Connect via Cloud SQL Auth Proxy and apply schema:

```bash
cloud-sql-proxy YOUR_PROJECT:REGION:zyvor-relay &
psql "$DATABASE_URL" -f backend/migrations/001_init.sql
```

## 3. Build and push image

```bash
export GCP_PROJECT_ID=YOUR_PROJECT
export GCP_REGION=asia-south1
./scripts/deploy-gke.sh build-push
```

## 4. Configure Kubernetes

1. Update `k8s/configmap.yaml` with project IDs and action gateway URL
2. Update `k8s/serviceaccount.yaml` with Workload Identity annotation
3. Install External Secrets Operator and apply `k8s/external-secret-example.yaml`
4. Do **not** commit real secrets; use Secret Manager

## 5. Deploy

```bash
./scripts/deploy-gke.sh apply
kubectl -n zyvor-relay rollout status deployment/relay
```

## 6. Live smoke test

Port-forward or use ingress:

```bash
kubectl -n zyvor-relay port-forward svc/relay 8080:8080
BASE=http://127.0.0.1:8080 ./scripts/smoke.sh
./scripts/reliability-matrix.sh
```

## 7. Chaos validation (manual)

See [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) for pod deletion, rolling updates, and zonal spread tests.

## Local validation without GCP

```bash
make deploy-validate
make reliability-matrix
```

This validates manifests and the postgres-tagged binary without pushing to a registry.
