.PHONY: test test-postgres backend frontend run zip postgres-up smoke-postgres reliability-matrix deploy-validate deploy-remote verify verify-postgres verify-remote

test:
	cd backend && go test ./...
	cd frontend && npm test

test-postgres: postgres-up
	cd backend && go test -tags postgres ./...

# Full local verification suite (L0–L7). See docs/VERIFICATION_SUITE.md
verify:
	chmod +x scripts/verify-all.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh
	./scripts/verify-all.sh

verify-postgres:
	chmod +x scripts/verify-all.sh
	WITH_POSTGRES=1 ./scripts/verify-all.sh

# Deploy + verify on remote (L0–L8). Example: make verify-remote H=80.79.5.173 U=sus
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

deploy-validate:
	chmod +x scripts/deploy-gke.sh scripts/reliability-matrix.sh scripts/deploy-remote.sh scripts/smoke.sh
	./scripts/deploy-gke.sh validate

# Remote deploy (guestkit-style). Example: make deploy-remote H=80.79.5.173 U=sus
deploy-remote:
	chmod +x scripts/deploy-remote.sh scripts/smoke.sh scripts/reliability-matrix.sh scripts/ux-api-matrix.sh
	./scripts/deploy-remote.sh "$(H)" "$(U)" --quick --build-local

backend:
	cd backend && go run ./cmd/relay

frontend:
	cd frontend && npm start

run:
	@echo "Terminal 1: make backend"
	@echo "Terminal 2: make frontend"
	@echo "Login: demo / demo"

zip:
	cd .. && zip -qr Zyvor_Relay_Enterprise.zip zyvor-relay-enterprise -x '*/node_modules/*' -x '*/.expo/*'
