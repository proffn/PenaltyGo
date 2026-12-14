SERVICES := ./internal/services/gameService ./internal/services/playerService ./internal/services/processors/game_finished_processor

.PHONY: up down test cov mock generate-api

up:
	docker compose up -d --build

down:
	docker compose down

test:
	go test -count=1 ./...

cov:
	go test -count=1 -coverprofile=services.out $(SERVICES)
	go tool cover -func=services.out

mock:
	mockery --config .mockery.yaml

generate-api:
	bash scripts/generate.sh