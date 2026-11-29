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


## Homework 11: Docker and infrastructure

### Dockerfiles

- `gateway/Dockerfile` uses a multi-stage build: Go 1.23 Alpine builder, static binary (`CGO_ENABLED=0`), and a small Alpine runtime image. The build context is the repository root because Gateway imports the sibling `ledger` module through `go.work`.
- `ledger/Dockerfile` validates and builds the Ledger library packages and packages its migrations. Ledger has no `main` package and remains a library imported by Gateway in this homework; its image is prepared for a later standalone service step and is not started by Compose.

### Docker Compose

The Compose stack contains PostgreSQL (`db`), Redis (`redis`) and Gateway (`gateway`). The assignment asks for at least the database and Gateway. Redis is included because the existing `ledger/app.New` factory requires a Redis connection at startup for the report cache; without it Gateway would exit before serving HTTP.

Copy the environment template and start the infrastructure:

```bash
cp .env.example .env
docker compose up -d db redis
docker compose ps
```

Apply the existing Goose migrations from the repository root. When running Goose on the host, use `localhost` because the database port is published:

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashcraft?sslmode=disable"
goose -dir ./ledger/migrations postgres "$DATABASE_URL" up
```

Then build and start Gateway:

```bash
docker compose up -d --build gateway
docker compose ps
docker compose logs -f gateway
```

Gateway connects to PostgreSQL using hostname `db` and to Redis using hostname `redis` inside the Compose network. It waits for both dependencies to become healthy before starting.

Stop the stack:

```bash
docker compose down
```

Remove the persistent PostgreSQL volume as well (destructive):

```bash
docker compose down -v
```

### Health check

`GET /ping` returns HTTP 200 and the plain-text body `pong`. Compose checks this endpoint from inside the Gateway container using `wget`; PostgreSQL and Redis have their own health checks.

```bash
curl -i http://localhost:8080/ping
# HTTP/1.1 200 OK
# pong
```

### API smoke checks

```bash
curl -i -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{"category":"еда","limit":5000}'

curl -i http://localhost:8080/api/budgets

curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":450,"category":"еда","description":"ланч","date":"2026-11-29"}'

curl -i http://localhost:8080/api/transactions

curl -i "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"

curl -i -X POST "http://localhost:8080/api/transactions/bulk?workers=4" \
  -H "Content-Type: application/json" \
  -d '[{"amount":100,"category":"еда","description":"покупка","date":"2026-11-29"}]'
```

### Build images individually

Gateway (run from the repository root because it needs both modules):

```bash
docker build -f gateway/Dockerfile -t cashcraft-gateway .
```

Ledger library image:

```bash
docker build -f ledger/Dockerfile -t cashcraft-ledger ./ledger
```

### Notes

- Goose migrations are deliberately an explicit step before Gateway starts; Compose does not run migrations automatically.
- The Gateway health check verifies HTTP process readiness. The application factory separately checks PostgreSQL and Redis connectivity during startup.
- Ledger is not a Compose service in homework 11, as required by the task: it is still linked into Gateway as a Go library. The Ledger Dockerfile is included and its package build is verified.


## Homework 12: Ledger gRPC service

### New architecture

Ledger now runs as an independent process and exposes a gRPC API on `:50051`. Gateway is an HTTP-to-gRPC adapter: it owns the public HTTP routes and DTOs, but all business operations are sent to Ledger through the generated-contract client.

```text
HTTP client
    |
    v
Gateway :8080  -- gRPC -->  Ledger :50051
                                |
                                v
                         Service / Domain
                                |
                         PostgreSQL + Redis
```

- `proto/ledger/v1/ledger.proto` defines the protobuf contract and RPC methods.
- `ledger/gen/ledger/v1` contains the Go protobuf/gRPC contract package shared by both modules.
- `ledger/transport/grpcserver` adapts RPC requests to the existing application service.
- `ledger/cmd/ledger` starts the gRPC server and owns database/cache initialization.
- `gateway/main.go` creates a gRPC client from `LEDGER_ADDR`; HTTP handlers call that client only.
- `GET /ping` remains a lightweight process check. `GET /ready` checks Ledger over gRPC.

The RPC contract covers AddTransaction, ListTransactions, SetBudget, ListBudgets, GetReportSummary and BulkImportTransactions. The bulk method is included to preserve the existing `/api/transactions/bulk` HTTP endpoint.

### gRPC error mapping

| Ledger gRPC status | Gateway HTTP status |
|---|---:|
| `InvalidArgument` | 400 |
| `FailedPrecondition` / `Aborted` | 409 |
| `DeadlineExceeded` / `Canceled` | 504 |
| `Unavailable` | 503 |
| Other / `Internal` | 500 |

### Environment

Copy `.env.example` to `.env` and adjust values if needed:

```bash
cp .env.example .env
```

- `DATABASE_URL` is assembled for Ledger by Compose using the `db` service hostname.
- `REDIS_ADDR` is set to `redis:6379` inside Compose.
- `LEDGER_PORT` defaults to `50051`.
- `LEDGER_ADDR` defaults in Compose to `ledger:50051`.
- `GATEWAY_PORT` defaults to `8080`.

### Generate protobuf code

Install `protoc`, `protoc-gen-go` and `protoc-gen-go-grpc`:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.2
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
```

Generate the contract package:

```bash
make proto
```

The generated package is stored in `ledger/gen/ledger/v1` and imported by both modules through the Go workspace.

### Run locally

Start infrastructure:

```bash
docker compose up -d db redis
```

Apply migrations before starting Ledger:

```bash
make migrate-up
```

Start Ledger and Gateway in separate terminals:

```bash
cd ledger && go run ./cmd/ledger
```

```bash
cd gateway && go run .
```

Or start the full Compose stand:

```bash
docker compose up -d --build
docker compose ps
docker compose logs -f ledger gateway
```

### HTTP smoke checks

```bash
curl -i http://localhost:8080/ping
curl -i http://localhost:8080/ready

curl -i -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{"category":"еда","limit":5000}'

curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":450,"category":"еда","description":"ланч","date":"2026-11-29"}'

curl -i http://localhost:8080/api/transactions
curl -i http://localhost:8080/api/budgets
curl -i "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"

curl -i -X POST "http://localhost:8080/api/transactions/bulk?workers=4" \
  -H "Content-Type: application/json" \
  -d '[{"amount":100,"category":"еда","description":"покупка","date":"2026-11-29"}]'
```

### Stop

```bash
docker compose down
```

To remove the PostgreSQL data volume as well (destructive):

```bash
docker compose down -v
```

### Deployment checklist

See `gateway/README_DEPLOY.md` for a concise Ubuntu VM checklist covering SSH, Docker Compose installation, repository setup, environment configuration, migrations, service startup, firewall and external HTTP checks.
