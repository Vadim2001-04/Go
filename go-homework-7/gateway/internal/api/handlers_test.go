package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"ledger"
)

func TestHTTPAPIWithPostgresAndRedis(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set DATABASE_URL to run PostgreSQL/Redis integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ledger.Init(ctx, databaseURL, envOrDefault("REDIS_ADDR", "localhost:6379"),
		os.Getenv("REDIS_PASSWORD"), 0); err != nil {
		t.Fatalf("initialize dependencies: %v", err)
	}
	t.Cleanup(func() { _ = ledger.Close() })

	mux := http.NewServeMux()
	NewHandler().RegisterRoutes(mux)
	category := "integration-" + time.Now().Format("20060102150405")

	budgetReq := httptest.NewRequest(http.MethodPost, "/api/budgets",
		strings.NewReader(`{"category":"`+category+`","limit":100}`))
	budgetRec := httptest.NewRecorder()
	mux.ServeHTTP(budgetRec, budgetReq)
	if budgetRec.Code != http.StatusCreated {
		t.Fatalf("create budget: status %d, body %s", budgetRec.Code, budgetRec.Body.String())
	}

	txReq := httptest.NewRequest(http.MethodPost, "/api/transactions",
		strings.NewReader(`{"amount":25,"category":"`+category+`","description":"test","date":"2026-11-29"}`))
	txRec := httptest.NewRecorder()
	mux.ServeHTTP(txRec, txReq)
	if txRec.Code != http.StatusCreated {
		t.Fatalf("create transaction: status %d, body %s", txRec.Code, txRec.Body.String())
	}

	conflictReq := httptest.NewRequest(http.MethodPost, "/api/transactions",
		strings.NewReader(`{"amount":100,"category":"`+category+`"}`))
	conflictRec := httptest.NewRecorder()
	mux.ServeHTTP(conflictRec, conflictReq)
	if conflictRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 for budget exceeded, got %d", conflictRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/transactions", nil)
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list transactions: status %d", listRec.Code)
	}
	var items []TransactionResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range items {
		if item.Category == category && item.Amount == 25 {
			found = true
		}
	}
	if !found {
		t.Fatal("transaction was not read back from PostgreSQL")
	}
}
