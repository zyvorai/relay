# GKE deployment guide

Deploy Zyvor Relay to GKE when a GCP project is available. For SSH/VM demo deploys, use [Remote SSH deploy](#remote-ssh-deploy) below.

## Prerequisites checklist

- [ ] GCP project with billing
- [ ] GKE cluster (>= 1.27) with Workload Identity enabled
- [ ] VPC with private service access for Cloud SQL
- [ ] Firebase project for FCM HTTP v1
- [ ] `gcloud`, `kubectl`, `terraform`, and `docker` installed locally
- [ ] Git remote for image CI (optional)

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

Connect via Cloud SQL Auth Proxy and apply **both** schemas:

```bash
cloud-sql-proxy YOUR_PROJECT:REGION:zyvor-relay &
psql "$DATABASE_URL" -f backend/migrations/001_init.sql
psql "$DATABASE_URL" -f backend/migrations/002_outbox_inbox.sql
```

## 3. Build and push image

```bash
export GCP_PROJECT_ID=YOUR_PROJECT
export GCP_REGION=asia-south1
./scripts/deploy-gke.sh build-push
```

Also build the Action Gateway image from `backend/cmd/action-gateway` if you run it as a separate Deployment.

## 4. Configure Kubernetes

1. Update `k8s/configmap.yaml` with project IDs and action gateway URL
2. Update `k8s/serviceaccount.yaml` with Workload Identity annotation
3. Apply CRDs: `kubectl apply -f k8s/crd-reliabilitypolicy.yaml` and optional `k8s/reliabilitypolicy-fasal.yaml`
4. Install External Secrets Operator and apply `k8s/external-secret-example.yaml`
5. Do **not** commit real secrets; use Secret Manager

## 5. Deploy

```bash
./scripts/deploy-gke.sh apply
kubectl -n zyvor-relay rollout status deployment/relay
```

## 6. Live smoke test

```bash
kubectl -n zyvor-relay port-forward svc/relay 8080:8080
BASE=http://127.0.0.1:8080 ./scripts/smoke.sh
./scripts/reliability-matrix.sh
./scripts/ux-api-matrix.sh
```

Or run the full orchestrator locally against the port-forward:

```bash
BASE=http://127.0.0.1:8080 ./scripts/verify-all.sh
```

## 7. Chaos validation (manual)

See [RELIABILITY_TEST_PLAN.md](RELIABILITY_TEST_PLAN.md) for pod deletion, rolling updates, and zonal spread tests.

## Remote SSH deploy

Guestkit-style deploy to a Linux host (no GKE required):

```bash
make deploy-remote H=80.79.5.173 U=sus
# equivalent:
./scripts/deploy-remote.sh 80.79.5.173 sus --quick --build-local
```

What it does:

1. SSH preflight  
2. Cross-compile `linux/amd64` Relay locally  
3. rsync sources + binary to `~/.deployments/zyvor-relay-enterprise`  
4. Start memory-store demo Relay on `:8080`  
5. Run smoke + reliability matrix + UX API matrix on the host  

```bash
./scripts/deploy-remote.sh HOST USER --verify-only   # re-test existing deploy
./scripts/deploy-remote.sh HOST USER --uninstall     # stop and remove
make verify-remote H=HOST U=USER                     # local L0–L7 then remote L8
```

Login after deploy: `demo` / `demo` · `curl http://HOST:8080/healthz`

## Local validation without GCP

```bash
make deploy-validate
make verify
```

This validates manifests, builds, unit tests, and API E2E without pushing to a registry.
