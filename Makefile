.PHONY: test test-postgres backend frontend run zip postgres-up smoke-postgres reliability-matrix deploy-validate

test:
	cd backend && go test ./...
	cd frontend && npm test

test-postgres: postgres-up
	cd backend && go test -tags postgres ./...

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
	chmod +x scripts/deploy-gke.sh scripts/reliability-matrix.sh
	./scripts/deploy-gke.sh validate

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
