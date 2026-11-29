package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ledger"
)

func resetLedger() {
	// The ledger package intentionally exposes business operations, not mutable storage.
	// Use unique categories in each test to avoid relying on internal state reset.
}

func newTestServer() *http.ServeMux {
	mux := http.NewServeMux()
	NewHandler().RegisterRoutes(mux)
	return mux
}

func TestCreateAndListTransactions(t *testing.T) {
	category := "api-test-transactions"
	if err := ledger.SetBudget(ledger.Budget{Category: category, Limit: 1000}); err != nil {
		t.Fatal(err)
	}

	mux := newTestServer()
	body := []byte(`{"amount":100,"category":"` + category + `","description":"test","date":"2026-11-29"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body = %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/transactions", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", rec.Code)
	}

	var result []TransactionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tx := range result {
		if tx.Category == category && tx.Amount == 100 {
			found = true
		}
	}
	if !found {
		t.Fatal("created transaction was not returned")
	}
}

func TestBudgetExceededReturnsConflict(t *testing.T) {
	category := "api-test-budget-conflict"
	if err := ledger.SetBudget(ledger.Budget{Category: category, Limit: 10}); err != nil {
		t.Fatal(err)
	}

	mux := newTestServer()
	body := []byte(`{"amount":11,"category":"` + category + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusConflict, rec.Body.String())
	}
}

func TestInvalidTransactionReturnsBadRequest(t *testing.T) {
	mux := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewBufferString(`{"amount":0,"category":"invalid"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestCreateAndListBudgets(t *testing.T) {
	mux := newTestServer()
	req := httptest.NewRequest(http.MethodPost, "/api/budgets", bytes.NewBufferString(`{"category":"api-test-budget-list","limit":250}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body = %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/budgets", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", rec.Code)
	}
}
