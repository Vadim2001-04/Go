# Go Homework 5 — REST API

The repository contains two Go modules:

- `gateway` — HTTP/JSON API on port `8080`.
- `ledger` — domain/business logic for transactions and budgets.

The Gateway imports the local `ledger` module using `require` and `replace` in `gateway/go.mod`. The root `go.work` also includes both modules for convenient local development.

## Run

From the repository root:

```bash
go run ./gateway
```

If your Go toolchain does not use the workspace automatically, run:

```bash
cd gateway
go run .
```

## Endpoints

| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/api/transactions` | Create a transaction | `201 Created` |
| GET | `/api/transactions` | List transactions | `200 OK` |
| POST | `/api/budgets` | Create or update a budget | `201 Created` |
| GET | `/api/budgets` | List budgets | `200 OK` |

All responses use `Content-Type: application/json; charset=utf-8`.

Errors use `{"error":"..."}`:
- `400` — invalid JSON or validation error.
- `409` — category budget exceeded.
- `500` — unexpected internal server error (reserved for unexpected failures).

## cURL examples

Create a budget:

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
  -d '{"amount":450,"category":"еда","description":"ланч","date":"2025-09-10"}'
```

List transactions:

```bash
curl http://localhost:8080/api/transactions
```

A transaction that makes total spending in its category exceed the configured budget returns `409 Conflict` with `{"error":"budget exceeded"}`.

## Tests

Run both modules from the repository root:

```bash
go test ./gateway/...
go test ./ledger/...
```

Or enter each module directory and run `go test ./...`.

Data is held in memory and is reset when the process exits.


## Homework 6 — Testing

The Ledger package exposes `ledger.Reset()` to clear in-memory state between tests.

Run all tests:

```bash
go test ./ledger/...
go test ./gateway/...
```

Run tests with coverage:

```bash
go test ./ledger/... -coverprofile=ledger-cover.out
go test ./gateway/... -coverprofile=gateway-cover.out
go tool cover -html=ledger-cover.out -o ledger-cover.html
go tool cover -html=gateway-cover.out -o gateway-cover.html
```

The test suite includes table-driven validation tests for transactions and budgets, budget-limit business-rule tests, and HTTP handler tests using `httptest`. Stateful tests intentionally do not call `t.Parallel()` because the Ledger service uses shared in-memory maps and slices; resetting shared state concurrently would create test interference and data races.

### HTTP scenarios covered

- `POST /api/budgets`: valid budget (`201`) and invalid JSON/data (`400`).
- `GET /api/budgets`: list budgets and empty JSON array (`[]`).
- `POST /api/transactions`: valid transaction (`201`), validation failures (`400`), budget exceeded (`409`).
- `GET /api/transactions`: list saved transactions and ensure rejected transactions are not stored.
- JSON content type and JSON error payloads.
- Logging middleware invokes the next handler.

Coverage measured in the available verification environment (Go 1.23.2, using a temporary copy with the module directive adjusted for that toolchain):

- Ledger: **81.2%** of statements.
- Gateway HTTP API package: **85.3%** of statements.

The Gateway `main` package has no direct unit tests; its routing and handler behavior are covered through `httptest` at the API package level. Coverage can vary slightly with Go version and future code changes.
