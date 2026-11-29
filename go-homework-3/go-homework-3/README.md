# Go Homework 3 — Budgets and I/O

This repository extends the Gateway and Ledger services from the previous homework.

## Structure

- `gateway/` — HTTP service with `GET /ping` on port `8080`.
- `ledger/` — in-memory transactions and category budgets loaded from JSON.

## Requirements

Go 1.24 or newer.

## Run Ledger

Run from the `ledger` directory so that `budgets.json` is found:

```bash
cd ledger
go run .
```

The program loads budgets, adds transactions within the limits, demonstrates a rejected transaction that exceeds the budget, and prints accepted transactions.

## Run Gateway

In a separate terminal:

```bash
cd gateway
go run .
```

Check the endpoint:

```bash
curl http://localhost:8080/ping
```

Expected response body: `pong`.

## Run tests

From each module directory:

```bash
go test ./...
```

The Ledger tests cover budget creation and update, accepted transactions, rejected transactions, and JSON loading/error handling.

## Budget file format

`ledger/budgets.json` contains a JSON array:

```json
[
  {
    "category": "еда",
    "limit": 5000,
    "period": "month"
  }
]
```

Budget and transaction data are stored in memory while the Ledger process is running. The JSON file is used to initialize budgets at startup.
