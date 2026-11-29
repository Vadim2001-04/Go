# Go Homework 7 — PostgreSQL and Redis

The project has two Go modules:

- `ledger` — PostgreSQL persistence, business rules, and Redis report cache.
- `gateway` — HTTP API on port `8080`; routes and JSON contracts remain compatible with the previous homework, with the report-summary endpoint included.

## Requirements

- Go 1.24+
- PostgreSQL 14+
- Redis 7+
- Goose CLI (`go install github.com/pressly/goose/v3/cmd/goose@latest`)

## Start infrastructure with Docker

```bash
docker run --name cashcraft-postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=cashcraft \
  -p 5432:5432 -d postgres:16

docker run --name cashcraft-redis \
  -p 6379:6379 -d redis:7-alpine
```

## Environment variables

The defaults are suitable for the Docker commands above:

```bash
DATABASE_URL=postgres://postgres:postgres@localhost:5432/cashcraft?sslmode=disable
REDIS_ADDR=localhost:6379
REDIS_DB=0
REDIS_PASSWORD=
```

Alternatively, if `DATABASE_URL` is not set, Ledger builds the PostgreSQL DSN from:

- `DB_HOST` (default `localhost`)
- `DB_PORT` (default `5432`)
- `DB_USER` (default `postgres`)
- `DB_PASSWORD` (default `postgres`)
- `DB_NAME` (default `cashcraft`)

## Apply and roll back migrations

From the repository root:

```bash
goose -dir ./ledger/migrations postgres "$DATABASE_URL" up
```

Rollback the latest migration:

```bash
goose -dir ./ledger/migrations postgres "$DATABASE_URL" down
```

The migrations create:

- `budgets`: `id`, unique `category`, positive `limit_amount NUMERIC(14,2)`.
- `expenses`: `id`, non-zero `amount NUMERIC(14,2)`, `category`, `description`, `date`; includes a `(category, date)` index.

## Run the application

Apply migrations first, then run Gateway (it initializes Ledger's PostgreSQL and Redis connections):

```bash
go run ./gateway
```

At startup the application pings both dependencies and logs successful connections. The SQL connection pool is configured with 10 maximum open connections, 5 idle connections, and a 5-minute connection lifetime.

## API endpoints

All responses use `Content-Type: application/json; charset=utf-8`.

| Method | Path | Description |
|---|---|---|
| POST | `/api/budgets` | Create or update a category budget |
| GET | `/api/budgets` | List budgets from PostgreSQL |
| POST | `/api/transactions` | Add a transaction, enforcing its category budget |
| GET | `/api/transactions` | List transactions from PostgreSQL |
| GET | `/api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD` | Spending totals, cached in Redis |

Errors use `{"error":"..."}`. Validation errors return `400`, budget exceeded returns `409`, and unexpected storage errors return `500`.

### cURL examples

Create/update a budget:

```bash
curl -i -X POST http://localhost:8080/api/budgets \
  -H "Content-Type: application/json" \
  -d '{"category":"еда","limit":5000}'
```

List budgets:

```bash
curl http://localhost:8080/api/budgets
```

Create a transaction:

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":450,"category":"еда","description":"ланч","date":"2026-11-29"}'
```

Try to exceed the budget (expected `409 Conflict`):

```bash
curl -i -X POST http://localhost:8080/api/transactions \
  -H "Content-Type: application/json" \
  -d '{"amount":5000,"category":"еда","description":"сверх лимита","date":"2026-11-29"}'
```

List transactions:

```bash
curl http://localhost:8080/api/transactions
```

Request a report twice. The first request calculates the aggregation from PostgreSQL and caches it; the second should be a cache hit:

```bash
curl "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"
curl "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"
```

Report cache keys have the format `report:summary:<from>:<to>` and expire after 30 seconds. Cache errors are logged and the report is still calculated from PostgreSQL.

## Tests

Unit validation tests:

```bash
go test ./ledger/...
```

PostgreSQL/Redis HTTP integration test (set `DATABASE_URL` and start both services first):

```bash
go test ./gateway/...
```

The integration test is skipped if `DATABASE_URL` is not set. It creates a unique category and checks budget creation, transaction persistence, budget rejection (`409`), and reading the saved transaction.

## Persistence check

1. Create a budget and a transaction through the API.
2. Stop Gateway.
3. Start Gateway again with the same `DATABASE_URL`.
4. Call `GET /api/budgets` and `GET /api/transactions`; the records remain because PostgreSQL is the source of truth.

Redis is only a cache. PostgreSQL remains the persistent source of truth.
