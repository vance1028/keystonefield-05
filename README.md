# Environment Sample Platform

Environment Sample Platform is a Go backend for managing environmental monitoring work from sampling plans through custody, laboratory batches, results, review, and disposition.

## Stack

- Go 1.26
- PostgreSQL 16
- `pgx/v5` connection pool
- `net/http` API with request IDs, structured errors, readiness checks, and panic recovery
- Background workers for assignment activation, sample expiration, and disposition due dates

## Domain flow

Plans contain collection sites and samples. Samples move through collection, custody handoff, receipt, testing, and disposition. Batches group samples for laboratory processing; results are submitted and reviewed. State transitions use optimistic versions and are recorded in an append-only audit chain. Idempotency keys protect retried write requests.

## Local setup

Requirements: Go 1.26 and Docker with Compose.

```sh
docker compose up -d postgres
go test ./... -count=1
go run ./cmd/server
```

The default database URL is `postgres://sample:sample@localhost:5432/environment_sample?sslmode=disable`. Copy `.env.example` or set `DATABASE_URL` when using another database. The server listens on `:8080` by default; `APP_ADDR`, pool sizes, worker interval, and shutdown timeout are configurable through environment variables.

## Checks

```sh
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
go run ../../.agents/skills/go-base-project-create/scripts/measure_project.go -root . -enforce
```

The migration in `migrations/001_initial.sql` is applied by the server on startup. Integration tests use the configured PostgreSQL database and are skipped when it is unavailable.

## HTTP endpoints

Health endpoints are `GET /healthz` and `GET /readyz`. The versioned API is rooted at `/v1` and includes plan, site, operator, assignment, sample, batch, result, disposition, and audit resources. The route list is defined in `internal/httpapi/api.go`.

## Container

Build and run the API image with:

```sh
docker build -t environment-sample-platform .
docker run --rm -p 8080:8080 --env DATABASE_URL=postgres://sample:sample@host.docker.internal:5432/environment_sample?sslmode=disable environment-sample-platform
```
