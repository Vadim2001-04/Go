SHELL := /bin/sh
-include .env
export

DATABASE_URL ?= postgres://cashcraft:cashcraft@localhost:5432/cashcraft?sslmode=disable
PROTOC ?= protoc
PROTO_INCLUDE ?= /usr/include
COVERAGE_DIR := coverage

.PHONY: build test coverage migrate-up migrate-down compose-up compose-down logs proto swagger fmt vet clean

build:
	cd auth && go build ./...
	cd ledger && go build ./...
	cd gateway && go build ./...

test:
	cd auth && go test -race ./...
	cd ledger && go test -race ./...
	cd gateway && go test -race ./...

coverage:
	mkdir -p $(COVERAGE_DIR)
	cd auth && go test -race -coverprofile=../$(COVERAGE_DIR)/auth.out ./...
	cd ledger && go test -race -coverprofile=../$(COVERAGE_DIR)/ledger.out ./...
	cd gateway && go test -race -coverprofile=../$(COVERAGE_DIR)/gateway.out ./...
	{ echo "mode: atomic"; for f in $(COVERAGE_DIR)/*.out; do tail -n +2 "$$f"; done; } > cover.out
	go tool cover -func=cover.out

migrate-up:
	goose -dir ./ledger/migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir ./ledger/migrations postgres "$(DATABASE_URL)" down

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down

logs:
	docker compose logs -f db redis migrate auth ledger gateway

proto:
	$(PROTOC) -I . -I "$(PROTO_INCLUDE)" \
		--go_out=./ledger --go_opt=module=ledger \
		--go-grpc_out=./ledger --go-grpc_opt=module=ledger \
		proto/ledger/v1/ledger.proto
	cd auth && $(PROTOC) -I . -I "$(PROTO_INCLUDE)" \
		--go_out=. --go_opt=module=auth \
		--go-grpc_out=. --go-grpc_opt=module=auth \
		proto/auth/v1/auth.proto

swagger:
	@echo "OpenAPI contract: docs/openapi.yaml"

fmt:
	gofmt -w $$(find auth ledger gateway -name '*.go' -type f)

vet:
	cd auth && go vet ./...
	cd ledger && go vet ./...
	cd gateway && go vet ./...

clean:
	rm -rf $(COVERAGE_DIR) cover.out
