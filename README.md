# golang-api-pre-test

REST API service for Product with Clean Architecture, PostgreSQL, Swagger, and tests.

## Requirements

- Go 1.22+
- Docker Desktop (for PostgreSQL in local/dev and integration/E2E tests)

## Start PostgreSQL

```bash
docker compose up -d db
```

## Run migrations

```bash
make migrate-up
```

## Start service

```bash
make run
```

Service listens on `:8080`.

- Swagger UI: `http://localhost:8080/api-docs`

## API

- `POST /product`
- `PATCH /product/{id}`

## Tests

Run unit tests (fast, no docker):

```bash
make test
```

Run repository integration tests (requires Docker):

```bash
make test-integration
```

Run component/E2E tests (HTTP server + DB, requires Docker):

```bash
make test-e2e
```

## Environment variables

The service uses these variables (defaults are set for local `docker compose`):

- `HTTP_ADDR` (default `:8080`)
- `DB_DSN` (default `postgres://postgres:postgres@localhost:5432/app?sslmode=disable`)

