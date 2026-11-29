package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ledger"
)

func newTestServer() *http.ServeMux {
	mux := http.NewServeMux()
	NewHandler().RegisterRoutes(mux)
	return mux
}

func performRequest(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func assertJSONContentType(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	got := rec.Header().Get("Content-Type")
	want := "application/json; charset=utf-8"
	if got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}
}

func TestBudgetEndpoints(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{name: "create valid budget", method: http.MethodPost, body: `{"category":"еда","limit":5000}`, wantStatus: http.StatusCreated},
		{name: "reject zero limit", method: http.MethodPost, body: `{"category":"еда","limit":0}`, wantStatus: http.StatusBadRequest},
		{name: "reject empty category", method: http.MethodPost, body: `{"category":"","limit":5000}`, wantStatus: http.StatusBadRequest},
		{name: "reject malformed JSON", method: http.MethodPost, body: `{bad json`, wantStatus: http.StatusBadRequest},
		{name: "list budgets", method: http.MethodGet, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			ledger.Reset()
			t.Cleanup(ledger.Reset)

			mux := newTestServer()
			rec := performRequest(mux, tt.method, "/api/budgets", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			assertJSONContentType(t, rec)

			if tt.wantStatus == http.StatusBadRequest {
				var payload map[string]string
				if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
					t.Fatalf("invalid JSON error response: %v", err)
				}
				if payload["error"] == "" {
					t.Fatal("expected non-empty error field")
				}
			}
		})
	}
}

func TestTransactionEndpointsAndBudgetConflict(t *testing.T) {
	ledger.Reset()
	t.Cleanup(ledger.Reset)

	mux := newTestServer()

	// Configure a budget before creating transactions.
	budgetRec := performRequest(mux, http.MethodPost, "/api/budgets", `{"category":"еда","limit":5000}`)
	if budgetRec.Code != http.StatusCreated {
		t.Fatalf("create budget status = %d; body=%s", budgetRec.Code, budgetRec.Body.String())
	}

	// A valid transaction is created.
	created := performRequest(mux, http.MethodPost, "/api/transactions",
		`{"amount":450,"category":"еда","description":"ланч","date":"2026-11-29"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create transaction status = %d; body=%s", created.Code, created.Body.String())
	}
	assertJSONContentType(t, created)

	var transaction TransactionResponse
	if err := json.Unmarshal(created.Body.Bytes(), &transaction); err != nil {
		t.Fatal(err)
	}
	if transaction.Amount != 450 || transaction.Category != "еда" || transaction.ID == 0 {
		t.Fatalf("unexpected created transaction: %+v", transaction)
	}

	// GET returns the previously created transaction.
	listed := performRequest(mux, http.MethodGet, "/api/transactions", "")
	if listed.Code != http.StatusOK {
		t.Fatalf("list transactions status = %d", listed.Code)
	}
	var transactions []TransactionResponse
	if err := json.Unmarshal(listed.Body.Bytes(), &transactions); err != nil {
		t.Fatal(err)
	}
	if len(transactions) != 1 {
		t.Fatalf("expected one transaction, got %d", len(transactions))
	}

	// A transaction that exceeds the remaining budget returns 409.
	exceeded := performRequest(mux, http.MethodPost, "/api/transactions",
		`{"amount":5000,"category":"еда","description":"over limit"}`)
	if exceeded.Code != http.StatusConflict {
		t.Fatalf("budget exceeded status = %d, want 409; body=%s", exceeded.Code, exceeded.Body.String())
	}
	assertJSONContentType(t, exceeded)
	var conflict map[string]string
	if err := json.Unmarshal(exceeded.Body.Bytes(), &conflict); err != nil {
		t.Fatal(err)
	}
	if conflict["error"] != "budget exceeded" {
		t.Fatalf("unexpected conflict payload: %v", conflict)
	}

	// The rejected transaction must not be present in storage.
	listed = performRequest(mux, http.MethodGet, "/api/transactions", "")
	if err := json.Unmarshal(listed.Body.Bytes(), &transactions); err != nil {
		t.Fatal(err)
	}
	if len(transactions) != 1 {
		t.Fatalf("rejected transaction was stored; count = %d", len(transactions))
	}
}

func TestInvalidTransactionRequests(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "malformed JSON", body: `{not-json`},
		{name: "zero amount", body: `{"amount":0,"category":"еда"}`},
		{name: "negative amount", body: `{"amount":-1,"category":"еда"}`},
		{name: "empty category", body: `{"amount":100,"category":""}`},
		{name: "invalid date", body: `{"amount":100,"category":"еда","date":"29-11-2026"}`},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			ledger.Reset()
			t.Cleanup(ledger.Reset)

			rec := performRequest(newTestServer(), http.MethodPost, "/api/transactions", tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
			}
			assertJSONContentType(t, rec)
			var payload map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if payload["error"] == "" {
				t.Fatal("expected error message")
			}
		})
	}
}

func TestEmptyListsReturnJSONArrays(t *testing.T) {
	ledger.Reset()
	t.Cleanup(ledger.Reset)

	mux := newTestServer()
	for _, path := range []string{"/api/transactions", "/api/budgets"} {
		rec := performRequest(mux, http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d", path, rec.Code)
		}
		assertJSONContentType(t, rec)
		if strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Fatalf("GET %s body = %q, want []", path, rec.Body.String())
		}
	}
}

func TestUnsupportedMethodReturnsMethodNotAllowed(t *testing.T) {
	mux := newTestServer()
	req := httptest.NewRequest(http.MethodDelete, "/api/budgets", bytes.NewBuffer(nil))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	assertJSONContentType(t, rec)
}

func TestLoggingMiddleware(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	handler := LoggingMiddleware(next)

	req := httptest.NewRequest(http.MethodGet, "/middleware-check", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called {
		t.Fatal("wrapped handler was not called")
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}
