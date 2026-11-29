# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN go test ./...

FROM alpine:3.21 AS runner
WORKDIR /app
COPY --from=builder /src/migrations ./migrations
# Ledger is imported by Gateway as a library in homework 11.
# A standalone Ledger container entrypoint is intentionally not started yet.
CMD ["sh", "-c", "echo 'Ledger library image is ready; run through Gateway in homework 11.'"]
