# syntax=docker/dockerfile:1

FROM golang:1.23-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git
COPY go.work ./
COPY gateway/go.mod gateway/go.mod
COPY ledger/go.mod ledger/go.mod
RUN go mod download

COPY gateway gateway
COPY ledger ledger
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gateway ./gateway

FROM alpine:3.21 AS runner
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=builder /out/gateway /app/gateway
EXPOSE 8080
USER 10001:10001
ENTRYPOINT ["/app/gateway"]
