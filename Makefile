.PHONY: e2e-ui test test-postgres backend frontend run zip postgres-up smoke-postgres reliability-matrix fasal-scenarios decision-backend-scenarios notify-flood deploy-validate deploy-remote deploy-k8s deploy-edge-k8s verify verify-postgres verify-remote compose-up compose-postgres compose-fasal-pubsub

test:
	cd backend && go test ./...
	cd frontend && npm test

# Browser e2e for the console (builds console + revati, runs Playwright in Chrome)
e2e-ui:
	./scripts/e2e-ui.sh

test-postgres: postgres-up
	cd backend && go test -tags postgres ./...

# Full local verification suite (L0–L7).
verify:
	chmod +x scripts/verify-all.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh scripts/fasal-scenarios.sh
	./scripts/verify-all.sh

fasal-scenarios:
	chmod +x scripts/fasal-scenarios.sh
	./scripts/fasal-scenarios.sh

decision-backend-scenarios:
	chmod +x scripts/decision-backend-scenarios.sh
	./scripts/decision-backend-scenarios.sh

notify-flood:
	chmod +x scripts/notify-flood.sh
	COUNT=$${COUNT:-100} ./scripts/notify-flood.sh

verify-postgres:
	chmod +x scripts/verify-all.sh
	WITH_POSTGRES=1 ./scripts/verify-all.sh

# Deploy + verify on edge/on-prem host. Example: make verify-remote H=<host> U=<user>
H ?=
U ?=
verify-remote:
	chmod +x scripts/verify-all.sh scripts/deploy-remote.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh
	WITH_REMOTE=1 REMOTE_HOST="$(H)" REMOTE_USER="$(U)" ./scripts/verify-all.sh

postgres-up:
	docker compose up -d postgres
	@until docker compose exec -T postgres pg_isready -U revati -d revati >/dev/null 2>&1; do sleep 1; done

smoke-postgres: postgres-up
	cd backend && go build -tags postgres -o revati ./cmd/revati
	@pkill -f '/zyvor-revati-enterprise/backend/revati' 2>/dev/null || true
	DATABASE_URL='postgres://revati:revati@127.0.0.1:5432/revati?sslmode=disable' \
		REVATI_STORAGE=postgres REVATI_DEMO=true REVATI_DEMO_USER=demo REVATI_DEMO_PASSWORD=demo \
		REVATI_JWT_SECRET=local-demo-only REVATI_ACTION_TARGETS='farm-controller=mock://farm-controller' \
		./backend/revati & echo $$! > .revati-postgres.pid
	@sleep 2
	BASE=http://127.0.0.1:8080 ./scripts/smoke.sh
	@kill $$(cat .revati-postgres.pid) 2>/dev/null || true; rm -f .revati-postgres.pid

reliability-matrix:
	./scripts/reliability-matrix.sh

# On-prem Kubernetes validate (no GCP)
deploy-validate:
	chmod +x scripts/deploy-k8s.sh scripts/deploy-remote.sh scripts/reliability-matrix.sh scripts/smoke.sh
	./scripts/deploy-k8s.sh validate

deploy-k8s:
	chmod +x scripts/deploy-k8s.sh
	./scripts/deploy-k8s.sh $(CMD)

# Edge / on-prem SSH deploy. Example: make deploy-remote H=<host> U=<user>
deploy-remote:
	chmod +x scripts/deploy-remote.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh
	./scripts/deploy-remote.sh "$(H)" "$(U)" --quick --build-local

# Full k3s edge stack: Postgres pod + Action Gateway + Revati + E2E
deploy-edge-k8s:
	chmod +x scripts/deploy-edge-k8s.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh
	./scripts/deploy-edge-k8s.sh "$(H)" "$(U)"

compose-up:
	docker compose up -d --build revati

compose-postgres:
	docker compose --profile postgres up -d --build postgres revati-postgres

# On-prem Pub/Sub-compatible gateway for Fasal. See examples/fasal-pubsub-gateway/README.md
compose-fasal-pubsub:
	docker compose --profile fasal-pubsub up -d --build revati fasal-pubsub-gateway

backend:
	cd backend && go run ./cmd/revati

frontend:
	cd frontend && npm start

run:
	@echo "On-prem/edge PoV"
	@echo "  Terminal 1: make backend"
	@echo "  Terminal 2: make frontend"
	@echo "  Login: demo / demo"
	@echo "  Edge:  make deploy-remote H=<host> U=<user>"

zip:
	cd .. && zip -qr Zyvor_Revati_Enterprise.zip zyvor-revati-enterprise -x '*/node_modules/*' -x '*/.expo/*'

.PHONY: site site-test
site-test:
	node --test site/tests/*.test.mjs
site:
	./scripts/build-site.sh
