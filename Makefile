.PHONY: help up down logs test integration smoke build

help:
	@echo "Available targets:"
	@echo "  make up           - start Docker Compose stack"
	@echo "  make down         - stop Docker Compose stack"
	@echo "  make logs         - show Docker Compose logs"
	@echo "  make test         - run Go tests"
	@echo "  make integration  - run Postgres integration test (requires TEST_DATABASE_URL)"
	@echo "  make smoke        - check /health and /swagger/index.html"
	@echo "  make build        - build Go API binary"

up:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f

test:
	go test ./...

integration:
	go test ./tests -run TestPostgresConstraintsAndReminderDedup -v

smoke:
	curl -fsS http://localhost:8080/health
	curl -fsS http://localhost:8080/swagger/index.html

build:
	go build -o bin/task-api ./cmd/api
