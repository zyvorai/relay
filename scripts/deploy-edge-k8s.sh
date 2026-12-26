#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Deploy full edge stack on remote k3s: Postgres pod + Action Gateway + Revati (hostPath binaries), E2E test.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
source "${SCRIPT_DIR}/lib/ports.sh"
TARGET_HOST="${1:-}"
TARGET_USER="${2:-${DEPLOY_SSH_USER:-}}"

if [[ -n "${TARGET_HOST}" && "${TARGET_HOST}" == *"@"* ]]; then
  TARGET_USER="${TARGET_HOST%%@*}"; TARGET_HOST="${TARGET_HOST#*@}"
fi
[[ -n "${TARGET_HOST}" && -n "${TARGET_USER}" ]] || { echo "Usage: $0 <host> <user>  (or set DEPLOY_SSH_USER)"; exit 1; }

REMOTE="${TARGET_USER}@${TARGET_HOST}"
SSH=(ssh -o BatchMode=yes -o LogLevel=ERROR -o ConnectTimeout=30)
RSYNC_SSH="ssh -o BatchMode=yes -o ConnectTimeout=30"

ok() { echo "  ✅ $*"; }
info() { echo "  💡 $*"; }
warn() { echo "  ⚠️  $*"; }
fail() { echo "  ❌ $*" >&2; exit 1; }
log_ok() { ok "$@"; }

REMOTE_DIR=$("${SSH[@]}" "${REMOTE}" 'echo ${DEPLOY_DIR:-$HOME/.deployments/zyvor-revati-enterprise}')

echo ""
echo "  Edge k8s stack → ${REMOTE}"
echo "  postgres + action-gateway + revati (NodePort ${REVATI_NODEPORT})"
echo ""

info "Stop host-level revati if any"
"${SSH[@]}" "${REMOTE}" 'pkill -f "/.deployments/zyvor-revati-enterprise/bin/revati" >/dev/null 2>&1 || true; echo ok' || warn "stop soft-fail"

info "Cross-compile postgres-tagged revati + gateway"
mkdir -p "${PROJECT_DIR}/backend/dist"
(
  cd "${PROJECT_DIR}/backend"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags postgres -trimpath -ldflags='-s -w' -o dist/revati-linux-amd64 ./cmd/revati
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o dist/action-gateway-linux-amd64 ./cmd/action-gateway
)
ok "Binaries built"

info "Sync project"
"${SSH[@]}" "${REMOTE}" "mkdir -p '${REMOTE_DIR}/backend/dist' '${REMOTE_DIR}/bin'"
rsync -az --delete \
  --exclude '.git/' --exclude 'frontend/node_modules/' --exclude 'frontend/.expo/' \
  --exclude 'backend/revati' --exclude 'backend/dist/' --exclude 'bin/' \
  --exclude '.revati-postgres.pid' --exclude '.run/' --exclude '*.log' \
  -e "${RSYNC_SSH}" \
  "${PROJECT_DIR}/" "${REMOTE}:${REMOTE_DIR}/"
rsync -az -e "${RSYNC_SSH}" \
  "${PROJECT_DIR}/backend/dist/revati-linux-amd64" \
  "${PROJECT_DIR}/backend/dist/action-gateway-linux-amd64" \
  "${REMOTE}:${REMOTE_DIR}/backend/dist/"
"${SSH[@]}" "${REMOTE}" "mkdir -p '${REMOTE_DIR}/bin' && cp -f '${REMOTE_DIR}/backend/dist/revati-linux-amd64' '${REMOTE_DIR}/bin/revati' && cp -f '${REMOTE_DIR}/backend/dist/action-gateway-linux-amd64' '${REMOTE_DIR}/bin/action-gateway' && chmod +x '${REMOTE_DIR}/bin/revati' '${REMOTE_DIR}/bin/action-gateway' && ls -la '${REMOTE_DIR}/bin'"
ok "Synced"

info "Render hostPath overlay and apply to k3s"
"${SSH[@]}" "${REMOTE}" env REMOTE_DIR="${REMOTE_DIR}" REVATI_NODEPORT="${REVATI_NODEPORT}" \
  REVATI_PORT="${REVATI_PORT}" ACTION_GATEWAY_PORT="${ACTION_GATEWAY_PORT}" \
  REVATI_OIDC_ISSUER="${REVATI_OIDC_ISSUER:-}" REVATI_OIDC_CLIENT_ID="${REVATI_OIDC_CLIENT_ID:-}" \
  REVATI_OIDC_REDIRECT_URI="${REVATI_OIDC_REDIRECT_URI:-}" REVATI_OIDC_ROLE_CLAIM="${REVATI_OIDC_ROLE_CLAIM:-}" \
  REVATI_OIDC_ADMIN_GROUPS="${REVATI_OIDC_ADMIN_GROUPS:-}" REVATI_OIDC_OPERATOR_GROUPS="${REVATI_OIDC_OPERATOR_GROUPS:-}" \
  REVATI_JWT_SECRET="${REVATI_JWT_SECRET:-}" \
  bash <<'REMOTE'
set -euo pipefail
KUBECTL="sudo k3s kubectl"
cd "${REMOTE_DIR}"
BIN_DIR="${REMOTE_DIR}/bin"
OVERLAY="${REMOTE_DIR}/.run/k8s-edge"
rm -rf "${OVERLAY}"
mkdir -p "${OVERLAY}"
cp -a k8s/. "${OVERLAY}/base" 2>/dev/null || true
# Flatten: use overlay generator
mkdir -p "${OVERLAY}/out"
# Build postgres-init configmap
$KUBECTL create namespace zyvor-revati --dry-run=client -o yaml | $KUBECTL apply -f -
$KUBECTL -n zyvor-revati create configmap postgres-init \
  --from-file=001_init.sql=backend/migrations/001_init.sql \
  --from-file=002_outbox_inbox.sql=backend/migrations/002_outbox_inbox.sql \
  --from-file=003_outbox_retry.sql=backend/migrations/003_outbox_retry.sql \
  --from-file=004_decision_backend.sql=backend/migrations/004_decision_backend.sql \
  --from-file=005_scenarios.sql=backend/migrations/005_scenarios.sql \
  --from-file=006_settings.sql=backend/migrations/006_settings.sql \
  --from-file=007_categories.sql=backend/migrations/007_categories.sql \
  --from-file=008_tenants.sql=backend/migrations/008_tenants.sql \
  --from-file=009_admin_audit.sql=backend/migrations/009_admin_audit.sql \
  --from-file=010_revoked_tokens.sql=backend/migrations/010_revoked_tokens.sql \
  --from-file=011_api_keys.sql=backend/migrations/011_api_keys.sql \
  --from-file=012_policy_payload_schema.sql=backend/migrations/012_policy_payload_schema.sql \
  --from-file=013_compensation.sql=backend/migrations/013_compensation.sql \
  --from-file=014_verify_deadline.sql=backend/migrations/014_verify_deadline.sql \
  --from-file=015_approvals.sql=backend/migrations/015_approvals.sql \
  --from-file=016_webhooks.sql=backend/migrations/016_webhooks.sql \
  --from-file=017_oncall.sql=backend/migrations/017_oncall.sql \
  --from-file=018_suppression.sql=backend/migrations/018_suppression.sql \
  --dry-run=client -o yaml | $KUBECTL apply -f -

# Apply core manifests with sed-patched hostPath deployments
$KUBECTL apply -f k8s/namespace.yaml
$KUBECTL apply -f k8s/serviceaccount.yaml
$KUBECTL apply -f k8s/configmap.yaml
# Use the caller's signing key, or a random one. Never a value published in this repository.
JWT="${REVATI_JWT_SECRET:-$(openssl rand -hex 32)}"
JWT="$JWT" awk '{i=index($0,"__REVATI_JWT_SECRET__"); if(i) $0=substr($0,1,i-1) ENVIRON["JWT"] substr($0,i+20); print}' k8s/secret.yaml | $KUBECTL apply -f -
# Ports come from config/ports.yaml (overridable via REVATI_PORT / ACTION_GATEWAY_PORT env)
$KUBECTL -n zyvor-revati patch configmap revati-config --type merge -p "$(cat <<EOF
{"data":{"REVATI_ADDR":":${REVATI_PORT}","REVATI_ACTION_TARGETS":"farm-controller=http://action-gateway.zyvor-revati.svc:${ACTION_GATEWAY_PORT}/v1/actions"}}
EOF
)"
# Optional enterprise OIDC (pass through from deploy host env; not secret — public PKCE client)
if [[ -n "${REVATI_OIDC_ISSUER:-}" ]]; then
  $KUBECTL -n zyvor-revati patch configmap revati-config --type merge -p "$(cat <<EOF
{"data":{"REVATI_OIDC_ISSUER":"${REVATI_OIDC_ISSUER}","REVATI_OIDC_CLIENT_ID":"${REVATI_OIDC_CLIENT_ID}","REVATI_OIDC_REDIRECT_URI":"${REVATI_OIDC_REDIRECT_URI}","REVATI_OIDC_ROLE_CLAIM":"${REVATI_OIDC_ROLE_CLAIM}","REVATI_OIDC_ADMIN_GROUPS":"${REVATI_OIDC_ADMIN_GROUPS}","REVATI_OIDC_OPERATOR_GROUPS":"${REVATI_OIDC_OPERATOR_GROUPS}"}}
EOF
)"
  echo "OIDC config patched into revati-config"
fi
$KUBECTL apply -f k8s/postgres.yaml
# NetworkPolicy optional — skip by default on clusters with broken admission webhooks
if [[ "${APPLY_NETPOL:-0}" == "1" ]]; then
  if ! $KUBECTL apply -f k8s/networkpolicy.yaml; then
    echo "⚠️  networkpolicy apply failed — continuing without NetPol"
  fi
else
  echo "skipping networkpolicy (set APPLY_NETPOL=1 to enable)"
fi
$KUBECTL apply -f k8s/crd-reliabilitypolicy.yaml
# Wait until CRD is established before applying sample
for _ in $(seq 1 30); do
  if $KUBECTL get crd reliabilitypolicies.revati.zyvor.dev >/dev/null 2>&1; then
    est=$($KUBECTL get crd reliabilitypolicies.revati.zyvor.dev -o jsonpath='{.status.conditions[?(@.type=="Established")].status}' 2>/dev/null || true)
    [[ "$est" == "True" ]] && break
  fi
  sleep 1
done
$KUBECTL apply -f k8s/reliabilitypolicy-fasal.yaml || echo "⚠️  ReliabilityPolicy sample skipped"

# Action gateway via hostPath + alpine (static binary)
cat <<EOF | $KUBECTL apply -f -
apiVersion: apps/v1
kind: Deployment
metadata:
  name: action-gateway
  namespace: zyvor-revati
  labels: {app: action-gateway}
spec:
  replicas: 1
  selector: {matchLabels: {app: action-gateway}}
  template:
    metadata: {labels: {app: action-gateway}}
    spec:
      containers:
        - name: action-gateway
          image: alpine:3.25
          imagePullPolicy: IfNotPresent
          command: ["/app/action-gateway"]
          env:
            - {name: ACTION_GATEWAY_ADDR, value: ":${ACTION_GATEWAY_PORT}"}
            - {name: ACTION_GATEWAY_STORE, value: "/data/gateway.json"}
          ports: [{name: http, containerPort: ${ACTION_GATEWAY_PORT}}]
          volumeMounts:
            - {name: bin, mountPath: /app, readOnly: true}
            - {name: data, mountPath: /data}
          readinessProbe: {httpGet: {path: /healthz, port: http}, initialDelaySeconds: 2, periodSeconds: 5}
          resources:
            requests: {cpu: "50m", memory: "64Mi"}
            limits: {cpu: "500m", memory: "256Mi"}
      volumes:
        - name: bin
          hostPath: {path: "${BIN_DIR}", type: Directory}
        - name: data
          emptyDir: {}
---
apiVersion: v1
kind: Service
metadata: {name: action-gateway, namespace: zyvor-revati}
spec:
  selector: {app: action-gateway}
  ports: [{name: http, port: ${ACTION_GATEWAY_PORT}, targetPort: http}]
EOF

# Revati via hostPath + alpine
cat <<EOF | $KUBECTL apply -f -
apiVersion: apps/v1
kind: Deployment
metadata:
  name: revati
  namespace: zyvor-revati
  labels: {app: revati}
spec:
  replicas: 1
  selector: {matchLabels: {app: revati}}
  strategy: {type: RollingUpdate, rollingUpdate: {maxUnavailable: 0, maxSurge: 1}}
  template:
    metadata: {labels: {app: revati}}
    spec:
      serviceAccountName: revati
      containers:
        - name: revati
          image: alpine:3.25
          imagePullPolicy: IfNotPresent
          command: ["/app/revati"]
          ports: [{name: http, containerPort: ${REVATI_PORT}}]
          envFrom:
            - {configMapRef: {name: revati-config}}
            - {secretRef: {name: revati-secrets}}
          volumeMounts:
            - {name: bin, mountPath: /app, readOnly: true}
          livenessProbe: {httpGet: {path: /healthz, port: http}, initialDelaySeconds: 8, periodSeconds: 10}
          readinessProbe: {httpGet: {path: /readyz, port: http}, initialDelaySeconds: 3, periodSeconds: 5}
          resources:
            requests: {cpu: "100m", memory: "128Mi"}
            limits: {cpu: "1", memory: "512Mi"}
      volumes:
        - name: bin
          hostPath: {path: "${BIN_DIR}", type: Directory}
---
apiVersion: v1
kind: Service
metadata: {name: revati, namespace: zyvor-revati}
spec:
  type: NodePort
  selector: {app: revati}
  ports: [{name: http, port: 80, targetPort: http, nodePort: ${REVATI_NODEPORT}}]
---
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata: {name: revati, namespace: zyvor-revati}
spec:
  minAvailable: 0
  selector: {matchLabels: {app: revati}}
EOF

echo "Waiting for postgres…"
$KUBECTL -n zyvor-revati rollout status deployment/postgres --timeout=240s
PGPOD=$($KUBECTL -n zyvor-revati get pod -l app=postgres -o jsonpath='{.items[0].metadata.name}')
for f in 001_init.sql 002_outbox_inbox.sql 003_outbox_retry.sql 004_decision_backend.sql 005_scenarios.sql 006_settings.sql 007_categories.sql 008_tenants.sql 009_admin_audit.sql 010_revoked_tokens.sql 011_api_keys.sql 012_policy_payload_schema.sql 013_compensation.sql 014_verify_deadline.sql 015_approvals.sql 016_webhooks.sql 017_oncall.sql 018_suppression.sql; do
  $KUBECTL -n zyvor-revati exec -i "$PGPOD" -- psql -U revati -d revati < "backend/migrations/${f}" >/dev/null 2>&1 || true
done
echo "Waiting for gateway + revati…"
$KUBECTL -n zyvor-revati rollout status deployment/action-gateway --timeout=180s
$KUBECTL -n zyvor-revati rollout status deployment/revati --timeout=180s
# hostPath binaries update in place — restart to pick up new builds
$KUBECTL -n zyvor-revati rollout restart deployment/action-gateway deployment/revati
$KUBECTL -n zyvor-revati rollout status deployment/action-gateway --timeout=180s
$KUBECTL -n zyvor-revati rollout status deployment/revati --timeout=180s
$KUBECTL -n zyvor-revati get pods,svc,pvc -o wide
REMOTE
log_ok "Workloads ready"

info "E2E on NodePort ${REVATI_NODEPORT}"
BASE="http://${TARGET_HOST}:${REVATI_NODEPORT}"
ok_ext=0
for _ in $(seq 1 60); do
  if curl -sf --max-time 3 "${BASE}/readyz" >/dev/null 2>&1; then ok_ext=1; break; fi
  sleep 2
done
[[ "$ok_ext" -eq 1 ]] || {
  warn "dumping pod status"
  "${SSH[@]}" "${REMOTE}" 'sudo k3s kubectl -n zyvor-revati get pods -o wide; sudo k3s kubectl -n zyvor-revati describe pod -l app=revati | tail -40'
  fail "API not reachable at ${BASE}"
}

curl -sf "${BASE}/healthz"; echo
curl -sf "${BASE}/readyz"; echo
export BASE
"${PROJECT_DIR}/scripts/smoke.sh"
"${PROJECT_DIR}/scripts/reliability-matrix.sh"
"${PROJECT_DIR}/scripts/ux-api-matrix.sh"

ok "Full stack E2E PASS"
echo ""
echo "  API:   ${BASE}"
echo "  Login: demo / demo"
echo "  NS:    zyvor-revati (postgres + action-gateway + revati)"
echo ""
