.PHONY: e2e-ui runner-health test test-postgres backend frontend run zip postgres-up smoke-postgres reliability-matrix fasal-scenarios decision-backend-scenarios fasal-pdfs notify-flood deploy-validate deploy-remote deploy-k8s deploy-edge-k8s verify verify-postgres verify-remote compose-up compose-postgres compose-fasal-pubsub

test:
	cd backend && go test ./...
	cd frontend && npm test

# Browser e2e for the console (builds console + relay, runs Playwright in Chrome)
e2e-ui:
	./scripts/e2e-ui.sh

# Read-only health check of the self-hosted CI runner (needs gh + ssh)
runner-health:
	./scripts/runner-health.sh

test-postgres: postgres-up
	cd backend && go test -tags postgres ./...

# Full local verification suite (L0–L7). See docs/VERIFICATION_SUITE.md
verify:
	chmod +x scripts/verify-all.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh scripts/fasal-scenarios.sh
	./scripts/verify-all.sh

fasal-scenarios:
	chmod +x scripts/fasal-scenarios.sh
	./scripts/fasal-scenarios.sh

decision-backend-scenarios:
	chmod +x scripts/decision-backend-scenarios.sh
	./scripts/decision-backend-scenarios.sh

fasal-pdfs:
	node scripts/build-fasal-pdfs.mjs

notify-flood:
	chmod +x scripts/notify-flood.sh
	COUNT=$${COUNT:-100} ./scripts/notify-flood.sh

verify-postgres:
	chmod +x scripts/verify-all.sh
	WITH_POSTGRES=1 ./scripts/verify-all.sh

# Deploy + verify on edge/on-prem host. Example: make verify-remote H=192.168.1.50 U=sus
H ?=
U ?= sus
verify-remote:
	chmod +x scripts/verify-all.sh scripts/deploy-remote.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh
	WITH_REMOTE=1 REMOTE_HOST="$(H)" REMOTE_USER="$(U)" ./scripts/verify-all.sh

postgres-up:
	docker compose up -d postgres
	@until docker compose exec -T postgres pg_isready -U relay -d relay >/dev/null 2>&1; do sleep 1; done

smoke-postgres: postgres-up
	cd backend && go build -tags postgres -o relay ./cmd/relay
	@pkill -f '/zyvor-relay-enterprise/backend/relay' 2>/dev/null || true
	DATABASE_URL='postgres://relay:relay@127.0.0.1:5432/relay?sslmode=disable' \
		RELAY_STORAGE=postgres RELAY_DEMO=true RELAY_DEMO_USER=demo RELAY_DEMO_PASSWORD=demo \
		RELAY_JWT_SECRET=local-demo-only RELAY_ACTION_TARGETS='farm-controller=mock://farm-controller' \
		./backend/relay & echo $$! > .relay-postgres.pid
	@sleep 2
	BASE=http://127.0.0.1:8080 ./scripts/smoke.sh
	@kill $$(cat .relay-postgres.pid) 2>/dev/null || true; rm -f .relay-postgres.pid

reliability-matrix:
	./scripts/reliability-matrix.sh

# On-prem Kubernetes validate (no GCP)
deploy-validate:
	chmod +x scripts/deploy-k8s.sh scripts/deploy-remote.sh scripts/reliability-matrix.sh scripts/smoke.sh
	./scripts/deploy-k8s.sh validate

deploy-k8s:
	chmod +x scripts/deploy-k8s.sh
	./scripts/deploy-k8s.sh $(CMD)

# Edge / on-prem SSH deploy. Example: make deploy-remote H=192.168.1.50 U=sus
deploy-remote:
	chmod +x scripts/deploy-remote.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh
	./scripts/deploy-remote.sh "$(H)" "$(U)" --quick --build-local

# Full k3s edge stack: Postgres pod + Action Gateway + Relay + E2E
deploy-edge-k8s:
	chmod +x scripts/deploy-edge-k8s.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh
	./scripts/deploy-edge-k8s.sh "$(H)" "$(U)"

compose-up:
	docker compose up -d --build relay

compose-postgres:
	docker compose --profile postgres up -d --build postgres relay-postgres

# On-prem Pub/Sub-compatible gateway for Fasal. See docs/FASAL_PUBSUB_GATEWAY.md
compose-fasal-pubsub:
	docker compose --profile fasal-pubsub up -d --build relay fasal-pubsub-gateway

backend:
	cd backend && go run ./cmd/relay

frontend:
	cd frontend && npm start

run:
	@echo "On-prem/edge PoV"
	@echo "  Terminal 1: make backend"
	@echo "  Terminal 2: make frontend"
	@echo "  Login: demo / demo"
	@echo "  Edge:  make deploy-remote H=<host> U=<user>"

zip:
	cd .. && zip -qr Zyvor_Relay_Enterprise.zip zyvor-relay-enterprise -x '*/node_modules/*' -x '*/.expo/*'

.PHONY: site site-test site-deploy-test site-publish
site-test:
	node --test site/tests/*.test.mjs
site:
	./scripts/build-site.sh
site-deploy-test:
	./scripts/site-deploy-test.sh
site-publish:
	./scripts/publish-site.sh
