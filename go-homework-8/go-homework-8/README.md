# Go Homework 8 — Clean Architecture

The project keeps the two existing services/modules and the HTTP API contract, while separating business rules from infrastructure.

## Project structure

```text
go-homework-8/
├── go.work
├── gateway/
│   ├── main.go
│   └── internal/api/
│       ├── dto.go
│       ├── handler.go
│       └── middleware.go
└── ledger/
    ├── migrations/
    ├── domain/
    │   ├── models.go
    │   └── repository.go
    ├── service/
    │   └── service.go
    ├── app/
    │   └── app.go
    └── internal/repository/
        ├── postgres/repository.go
        └── redis/cache.go
```

## Responsibilities and dependencies

- **domain** (public package so Gateway can use its types) — `Transaction`, `Budget`, validation, domain errors and repository interfaces. It imports no SQL, Redis or HTTP packages.
- **repository/postgres** — implements domain repository contracts using SQL. It knows the domain but not Gateway.
- **repository/redis** — implements the report cache contract used by the service.
- **service** (public interface for the separate Gateway module) — contains business rules and depends on domain interfaces, not concrete database implementations.
- **app** (public factory package) — composition root. Reads environment configuration, opens and pings PostgreSQL and Redis, creates repositories and service, and returns the ready service plus a close function.
- **gateway** — handles HTTP DTOs and status codes. It receives the service interface and does not import SQL drivers or repository implementations.

Dependency direction:

```text
Gateway -> Service interface
App factory -> PostgreSQL adapter + Redis adapter + Service
Service -> Domain contracts
PostgreSQL adapter -> Domain
Domain -> no infrastructure packages
```

## Infrastructure setup

Start PostgreSQL and Redis:

```bash
docker run --name cashcraft-postgres \
  -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=cashcraft -p 5432:5432 -d postgres:16

docker run --name cashcraft-redis -p 6379:6379 -d redis:7-alpine
```

Environment variables:

```bash
DATABASE_URL=postgres://postgres:postgres@localhost:5432/cashcraft?sslmode=disable
REDIS_ADDR=localhost:6379
REDIS_DB=0
REDIS_PASSWORD=
```

Apply migrations before starting the application:

```bash
goose -dir ./ledger/migrations postgres "$DATABASE_URL" up
```

Rollback the latest migration:

```bash
goose -dir ./ledger/migrations postgres "$DATABASE_URL" down
```

Migrations are intentionally not run by the factory.

## Run

From the repository root:

```bash
cd gateway
go run .
```

`gateway/main.go` calls `app.New(...)`, receives the service and `closeFn`, injects the service into the HTTP handler and defers resource cleanup. If dependency initialization fails, Gateway logs the error and exits.

## API

The previous endpoint paths and JSON DTO contracts are preserved:

| Method | Path | Purpose |
|---|---|---|
| POST | `/api/budgets` | Create/update budget |
| GET | `/api/budgets` | List budgets |
| POST | `/api/transactions` | Add transaction with validation and budget check |
| GET | `/api/transactions` | List transactions |
| GET | `/api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` | Report with Redis cache |

Example:

```bash
curl -i -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{"category":"еда","limit":5000}'

curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":450,"category":"еда","description":"ланч","date":"2026-11-29"}'

curl http://localhost:8080/api/transactions
curl http://localhost:8080/api/budgets
curl "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"
```

## Tests

Domain validation and service business-rule tests do not require PostgreSQL:

```bash
cd ledger
go test ./domain/... ./service/...
```

The HTTP integration test is enabled when `DATABASE_URL` is configured and PostgreSQL/Redis are running:

```bash
cd gateway
go test ./...
```

## Important design choices

- The service validates a transaction before accessing repositories.
- The service checks the category budget and accumulated spending before inserting a transaction.
- SQL statements exist only in `repository/postgres`.
- The service uses interfaces; tests can provide an in-memory fake repository.
- Gateway knows only the service contract and domain DTO conversions, not database drivers.
- Redis is optional to the service (`nil` cache disables caching); cache failures do not prevent report calculation from PostgreSQL.
