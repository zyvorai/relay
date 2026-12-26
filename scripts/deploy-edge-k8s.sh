#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Deploy full edge stack on remote k3s: Postgres pod + Action Gateway + Relay (hostPath binaries), E2E test.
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

REMOTE_DIR=$("${SSH[@]}" "${REMOTE}" 'echo ${DEPLOY_DIR:-$HOME/.deployments/zyvor-relay-enterprise}')

echo ""
echo "  Edge k8s stack → ${REMOTE}"
echo "  postgres + action-gateway + relay (NodePort ${RELAY_NODEPORT})"
echo ""

info "Stop host-level relay if any"
"${SSH[@]}" "${REMOTE}" 'pkill -f "/.deployments/zyvor-relay-enterprise/bin/relay" >/dev/null 2>&1 || true; echo ok' || warn "stop soft-fail"

info "Cross-compile postgres-tagged relay + gateway"
mkdir -p "${PROJECT_DIR}/backend/dist"
(
  cd "${PROJECT_DIR}/backend"
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -tags postgres -trimpath -ldflags='-s -w' -o dist/relay-linux-amd64 ./cmd/relay
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o dist/action-gateway-linux-amd64 ./cmd/action-gateway
)
ok "Binaries built"

info "Sync project"
"${SSH[@]}" "${REMOTE}" "mkdir -p '${REMOTE_DIR}/backend/dist' '${REMOTE_DIR}/bin'"
rsync -az --delete \
  --exclude '.git/' --exclude 'frontend/node_modules/' --exclude 'frontend/.expo/' \
  --exclude 'backend/relay' --exclude 'backend/dist/' --exclude 'bin/' \
  --exclude '.relay-postgres.pid' --exclude '.run/' --exclude '*.log' \
  -e "${RSYNC_SSH}" \
  "${PROJECT_DIR}/" "${REMOTE}:${REMOTE_DIR}/"
rsync -az -e "${RSYNC_SSH}" \
  "${PROJECT_DIR}/backend/dist/relay-linux-amd64" \
  "${PROJECT_DIR}/backend/dist/action-gateway-linux-amd64" \
  "${REMOTE}:${REMOTE_DIR}/backend/dist/"
"${SSH[@]}" "${REMOTE}" "mkdir -p '${REMOTE_DIR}/bin' && cp -f '${REMOTE_DIR}/backend/dist/relay-linux-amd64' '${REMOTE_DIR}/bin/relay' && cp -f '${REMOTE_DIR}/backend/dist/action-gateway-linux-amd64' '${REMOTE_DIR}/bin/action-gateway' && chmod +x '${REMOTE_DIR}/bin/relay' '${REMOTE_DIR}/bin/action-gateway' && ls -la '${REMOTE_DIR}/bin'"
ok "Synced"

info "Render hostPath overlay and apply to k3s"
"${SSH[@]}" "${REMOTE}" env REMOTE_DIR="${REMOTE_DIR}" RELAY_NODEPORT="${RELAY_NODEPORT}" \
  RELAY_PORT="${RELAY_PORT}" ACTION_GATEWAY_PORT="${ACTION_GATEWAY_PORT}" \
  RELAY_OIDC_ISSUER="${RELAY_OIDC_ISSUER:-}" RELAY_OIDC_CLIENT_ID="${RELAY_OIDC_CLIENT_ID:-}" \
  RELAY_OIDC_REDIRECT_URI="${RELAY_OIDC_REDIRECT_URI:-}" RELAY_OIDC_ROLE_CLAIM="${RELAY_OIDC_ROLE_CLAIM:-}" \
  RELAY_OIDC_ADMIN_GROUPS="${RELAY_OIDC_ADMIN_GROUPS:-}" RELAY_OIDC_OPERATOR_GROUPS="${RELAY_OIDC_OPERATOR_GROUPS:-}" \
  RELAY_JWT_SECRET="${RELAY_JWT_SECRET:-}" \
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
$KUBECTL create namespace zyvor-relay --dry-run=client -o yaml | $KUBECTL apply -f -
$KUBECTL -n zyvor-relay create configmap postgres-init \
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
JWT="${RELAY_JWT_SECRET:-$(openssl rand -hex 32)}"
JWT="$JWT" awk '{i=index($0,"__RELAY_JWT_SECRET__"); if(i) $0=substr($0,1,i-1) ENVIRON["JWT"] substr($0,i+20); print}' k8s/secret.yaml | $KUBECTL apply -f -
# Ports come from config/ports.yaml (overridable via RELAY_PORT / ACTION_GATEWAY_PORT env)
$KUBECTL -n zyvor-relay patch configmap relay-config --type merge -p "$(cat <<EOF
{"data":{"RELAY_ADDR":":${RELAY_PORT}","RELAY_ACTION_TARGETS":"farm-controller=http://action-gateway.zyvor-relay.svc:${ACTION_GATEWAY_PORT}/v1/actions"}}
EOF
)"
# Optional enterprise OIDC (pass through from deploy host env; not secret — public PKCE client)
if [[ -n "${RELAY_OIDC_ISSUER:-}" ]]; then
  $KUBECTL -n zyvor-relay patch configmap relay-config --type merge -p "$(cat <<EOF
{"data":{"RELAY_OIDC_ISSUER":"${RELAY_OIDC_ISSUER}","RELAY_OIDC_CLIENT_ID":"${RELAY_OIDC_CLIENT_ID}","RELAY_OIDC_REDIRECT_URI":"${RELAY_OIDC_REDIRECT_URI}","RELAY_OIDC_ROLE_CLAIM":"${RELAY_OIDC_ROLE_CLAIM}","RELAY_OIDC_ADMIN_GROUPS":"${RELAY_OIDC_ADMIN_GROUPS}","RELAY_OIDC_OPERATOR_GROUPS":"${RELAY_OIDC_OPERATOR_GROUPS}"}}
EOF
)"
  echo "OIDC config patched into relay-config"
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
  if $KUBECTL get crd reliabilitypolicies.relay.zyvor.dev >/dev/null 2>&1; then
    est=$($KUBECTL get crd reliabilitypolicies.relay.zyvor.dev -o jsonpath='{.status.conditions[?(@.type=="Established")].status}' 2>/dev/null || true)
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
  namespace: zyvor-relay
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
metadata: {name: action-gateway, namespace: zyvor-relay}
spec:
  selector: {app: action-gateway}
  ports: [{name: http, port: ${ACTION_GATEWAY_PORT}, targetPort: http}]
EOF

# Relay via hostPath + alpine
cat <<EOF | $KUBECTL apply -f -
apiVersion: apps/v1
kind: Deployment
metadata:
  name: relay
  namespace: zyvor-relay
  labels: {app: relay}
spec:
  replicas: 1
  selector: {matchLabels: {app: relay}}
  strategy: {type: RollingUpdate, rollingUpdate: {maxUnavailable: 0, maxSurge: 1}}
  template:
    metadata: {labels: {app: relay}}
    spec:
      serviceAccountName: relay
      containers:
        - name: relay
          image: alpine:3.25
          imagePullPolicy: IfNotPresent
          command: ["/app/relay"]
          ports: [{name: http, containerPort: ${RELAY_PORT}}]
          envFrom:
            - {configMapRef: {name: relay-config}}
            - {secretRef: {name: relay-secrets}}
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
metadata: {name: relay, namespace: zyvor-relay}
spec:
  type: NodePort
  selector: {app: relay}
  ports: [{name: http, port: 80, targetPort: http, nodePort: ${RELAY_NODEPORT}}]
---
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata: {name: relay, namespace: zyvor-relay}
spec:
  minAvailable: 0
  selector: {matchLabels: {app: relay}}
EOF

echo "Waiting for postgres…"
$KUBECTL -n zyvor-relay rollout status deployment/postgres --timeout=240s
PGPOD=$($KUBECTL -n zyvor-relay get pod -l app=postgres -o jsonpath='{.items[0].metadata.name}')
for f in 001_init.sql 002_outbox_inbox.sql 003_outbox_retry.sql 004_decision_backend.sql 005_scenarios.sql 006_settings.sql 007_categories.sql 008_tenants.sql 009_admin_audit.sql 010_revoked_tokens.sql 011_api_keys.sql 012_policy_payload_schema.sql 013_compensation.sql 014_verify_deadline.sql 015_approvals.sql 016_webhooks.sql 017_oncall.sql 018_suppression.sql; do
  $KUBECTL -n zyvor-relay exec -i "$PGPOD" -- psql -U relay -d relay < "backend/migrations/${f}" >/dev/null 2>&1 || true
done
echo "Waiting for gateway + relay…"
$KUBECTL -n zyvor-relay rollout status deployment/action-gateway --timeout=180s
$KUBECTL -n zyvor-relay rollout status deployment/relay --timeout=180s
# hostPath binaries update in place — restart to pick up new builds
$KUBECTL -n zyvor-relay rollout restart deployment/action-gateway deployment/relay
$KUBECTL -n zyvor-relay rollout status deployment/action-gateway --timeout=180s
$KUBECTL -n zyvor-relay rollout status deployment/relay --timeout=180s
$KUBECTL -n zyvor-relay get pods,svc,pvc -o wide
REMOTE
log_ok "Workloads ready"

info "E2E on NodePort ${RELAY_NODEPORT}"
BASE="http://${TARGET_HOST}:${RELAY_NODEPORT}"
ok_ext=0
for _ in $(seq 1 60); do
  if curl -sf --max-time 3 "${BASE}/readyz" >/dev/null 2>&1; then ok_ext=1; break; fi
  sleep 2
done
[[ "$ok_ext" -eq 1 ]] || {
  warn "dumping pod status"
  "${SSH[@]}" "${REMOTE}" 'sudo k3s kubectl -n zyvor-relay get pods -o wide; sudo k3s kubectl -n zyvor-relay describe pod -l app=relay | tail -40'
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
echo "  NS:    zyvor-relay (postgres + action-gateway + relay)"
echo ""
