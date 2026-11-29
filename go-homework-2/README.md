# Go Homework 2 — Functions

The repository contains two independent Go modules:

- `gateway` — HTTP service exposing `GET /ping` on port `8080`.
- `ledger` — in-memory transaction storage with `AddTransaction` and `ListTransactions`.

## Requirements

Go 1.24 or newer.

## Run Gateway

From the repository root:

```bash
cd gateway
go run .
```

Check the endpoint in another terminal:

```bash
curl http://localhost:8080/ping
```

Expected response body: `pong` (HTTP 200).

## Run Ledger

From the repository root, in a separate terminal:

```bash
cd ledger
go run .
```

The program adds three sample transactions and prints the stored list.

## Verify both modules

Run from each module directory:

```bash
go test ./...
```

The transaction storage is in memory and is reset whenever the Ledger program exits.
