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
RUN cd gateway && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gateway .

FROM alpine:3.21 AS runner
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=builder /out/gateway /app/gateway
EXPOSE 8080
USER 10001:10001
ENTRYPOINT ["/app/gateway"]
