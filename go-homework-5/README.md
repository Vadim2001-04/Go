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
