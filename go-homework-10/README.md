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
| GET | `/api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` | Parallel category report with Redis cache |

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


## Homework 9: concurrency and request cancellation

### Request timeout

All API routes are wrapped in `api.TimeoutMiddleware(2 * time.Second)`. The middleware creates a request-scoped `context.WithTimeout`, passes it through `r.WithContext(ctx)`, and returns JSON with HTTP `504 Gateway Timeout` when the deadline is exceeded.

The middleware buffers the response until the handler returns, so it can consistently replace a late response with the timeout response. Cancellation is cooperative: handlers and database operations must observe the request context. PostgreSQL methods use `QueryContext`, `QueryRowContext`, and `ExecContext`; Redis cache calls also receive the same context.

The timeout can be adjusted in `gateway/main.go`:

```go
api.TimeoutMiddleware(2 * time.Second)
```

### Parallel report calculation

`GET /api/reports/summary?from=2026-11-01&to=2026-11-30`:

1. Validates both dates and their order.
2. Reads distinct expense categories for the selected period.
3. Starts one goroutine per category to calculate its sum.
4. Passes the request context to every repository/database operation.
5. Coordinates workers with `sync.WaitGroup`; results are sent through a buffered channel and combined after the workers finish.
6. Starts a `time.Ticker` heartbeat goroutine that logs progress every 400 ms. It stops on completion/cancellation and the method waits for it to exit.
7. Caches a successful result in Redis for 30 seconds.

Example:

```bash
curl -i "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"
```

Example response:

```json
{
  "from": "2026-11-01",
  "to": "2026-11-30",
  "total": 2023.56,
  "by_category": {
    "еда": 1234.56,
    "транспорт": 789.00
  }
}
```

A malformed date returns `400 Bad Request`. A request that exceeds the configured two-second deadline returns `504 Gateway Timeout` with `{"error":"request timeout"}`.

### Run tests

```bash
cd ledger
go test ./domain/... ./service/...
```

```bash
cd gateway
go test ./...
```

For concurrency checks, also run:

```bash
cd ledger
go test -race ./domain/... ./service/...
```


## Homework 10: channels, synchronization, and worker pool

### Bulk transaction import

`POST /api/transactions/bulk` accepts a JSON array in the same format as the single-transaction endpoint.

The optional `workers` query parameter controls the worker count. The default is `4`; values below `1` are rejected with `400 Bad Request`. The service caps the worker count at the number of submitted transactions.

Example request:

```bash
curl -i -X POST "http://localhost:8080/api/transactions/bulk?workers=4" \
  -H "Content-Type: application/json" \
  -d '[
    {"amount":450,"category":"еда","description":"обед","date":"2026-11-29"},
    {"amount":120,"category":"транспорт","description":"автобус","date":"2026-11-29"},
    {"amount":0,"category":"еда","description":"некорректная сумма","date":"2026-11-29"}
  ]'
```

Example response (HTTP 200, including partial failures):

```json
{
  "accepted": 2,
  "rejected": 1,
  "errors": [
    {"index": 2, "error": "transaction amount must be greater than zero"}
  ]
}
```

### Worker pool implementation

Ledger creates a `jobs` channel and sends each transaction with its original input index. A fixed number of worker goroutines consume jobs, call the existing `AddTransaction` business operation, and publish success or failure to the buffered `results` channel.

`sync.WaitGroup` tracks all workers. After the producer closes `jobs`, a coordinator waits for every worker and closes `results`. A single collector consumes `results` and updates the accepted/rejected counters and indexed error list. Since only the collector writes the summary, no mutex or atomic counter is needed.

Each worker checks `ctx.Err()` before processing a job. The request context is passed through `AddTransaction` to every repository call. When the request is cancelled or times out, remaining queued jobs are reported as rejected and the service returns the partial summary together with the context error; Gateway maps cancellation/timeout to HTTP 504.

### Tests

```bash
cd ledger
go test -race ./domain/... ./service/...
```

The service tests cover mixed valid/invalid imports, empty input, cancellation, and safe concurrent repository access in the in-memory test double.
