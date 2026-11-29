SHELL := /bin/sh
-include .env
export
DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/cashcraft?sslmode=disable
PROTO_FILE := proto/ledger/v1/ledger.proto

.PHONY: build test migrate-up migrate-down compose-up compose-down logs proto

build:
	cd ledger && go build ./...
	cd gateway && go build ./...

test:
	cd ledger && go test -race ./...
	cd gateway && go test ./...

migrate-up:
	goose -dir ./ledger/migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir ./ledger/migrations postgres "$(DATABASE_URL)" down

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down

logs:
	docker compose logs -f db redis ledger gateway

proto:
	protoc -I . -I "$$(go env GOPATH)/pkg/mod" \
		--go_out=./ledger --go_opt=module=ledger \
		--go-grpc_out=./ledger --go-grpc_opt=module=ledger \
		$(PROTO_FILE)
