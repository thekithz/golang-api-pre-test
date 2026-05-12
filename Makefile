.PHONY: run test test-integration test-e2e migrate-up migrate-down swag docker-up docker-down

HTTP_ADDR ?= :8080
DB_DSN ?= postgres://postgres:postgres@localhost:5432/app?sslmode=disable

run:
	HTTP_ADDR=$(HTTP_ADDR) DB_DSN=$(DB_DSN) go run ./cmd/api

test:
	go test ./... -count=1

test-integration:
	go test ./... -count=1 -tags=integration

test-e2e:
	go test ./... -count=1 -tags=e2e

migrate-up:
	go run ./cmd/api migrate up

migrate-down:
	go run ./cmd/api migrate down

swag:
	@echo "Swagger is served from docs/openapi.yaml at /api-docs (no code generation)."

docker-up:
	docker compose up -d

docker-down:
	docker compose down -v

