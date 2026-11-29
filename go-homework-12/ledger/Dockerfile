# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.work ./
COPY ledger/go.mod ledger/go.mod
COPY gateway/go.mod gateway/go.mod
RUN go mod download
COPY ledger ledger
COPY gateway gateway
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ledger ./ledger/cmd/ledger

FROM alpine:3.21 AS runner
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /out/ledger /app/ledger
EXPOSE 50051
USER 10001:10001
ENTRYPOINT ["/app/ledger"]
