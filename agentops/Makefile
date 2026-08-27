.PHONY: build test run docker
build:
	go build ./cmd/agentops

test:
	go test ./...

run:
	STATE_PATH=./data/state.json DOMAIN_PACK=./domain-packs/generic.json SKILLS_DIR=./skills CONNECTORS_PATH=./configs/connectors.json SCHEDULES_PATH=./configs/schedules.json go run ./cmd/agentops

docker:
	docker build -t agentops:dev .
