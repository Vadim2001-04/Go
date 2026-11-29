# Go Homework 4 — Object-Oriented Programming

This repository contains the Gateway and Ledger modules. The Ledger service now uses the `Validatable` interface to separate validation from business logic.

## Structure

- `gateway/` — HTTP service with `GET /ping` on port `8080`.
- `ledger/` — transactions, budgets, JSON loading, and interface-based validation.

## Requirements

Go 1.24 or newer.

## Run Ledger

Run from the `ledger` directory so `budgets.json` can be found:

```bash
cd ledger
go run .
```

The application demonstrates `CheckValid` with both `Transaction` and `Budget`, loads budgets, accepts a transaction within a limit, rejects a transaction that exceeds the limit, and prints accepted transactions.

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

Ledger tests cover transaction validation, budget validation, interface-based validation, budget enforcement, and JSON loading.

## Validation rules

- A transaction must have a positive amount and a non-empty category.
- If a transaction date is supplied, it must use `YYYY-MM-DD`.
- A budget must have a non-empty category and a positive limit.
- `AddTransaction` and `SetBudget` validate their inputs before changing application state.
