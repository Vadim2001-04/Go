# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.work ./
COPY auth/go.mod auth/go.mod
COPY gateway/go.mod gateway/go.mod
COPY ledger/go.mod ledger/go.mod
RUN cd auth && GOWORK=off go mod download && cd ../ledger && GOWORK=off go mod download && cd ../gateway && GOWORK=off go mod download
COPY auth auth
COPY gateway gateway
COPY ledger ledger
RUN cd ledger && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ledger ./cmd/ledger

FROM alpine:3.21 AS runner
RUN apk add --no-cache ca-certificates busybox-extras
WORKDIR /app
COPY --from=builder /out/ledger /app/ledger
EXPOSE 50051
USER 10001:10001
ENTRYPOINT ["/app/ledger"]
