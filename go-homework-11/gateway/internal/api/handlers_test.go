package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"ledger/app"
)

func TestHTTPAPIWithPostgresAndRedis(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("set DATABASE_URL to run PostgreSQL/Redis integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	appService, closeFn, err := app.New(ctx, app.ConfigFromEnv())
	if err != nil {
		t.Fatalf("initialize application: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })

	mux := http.NewServeMux()
	NewHandler(appService).RegisterRoutes(mux)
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
}

func TestPingEndpoint(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(nil).RegisterRoutes(mux)

	request := httptest.NewRequest(http.MethodGet, "/ping", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if strings.TrimSpace(recorder.Body.String()) != "pong" {
		t.Fatalf("expected pong, got %q", recorder.Body.String())
	}
}

func TestPingEndpointRejectsOtherMethods(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(nil).RegisterRoutes(mux)

	request := httptest.NewRequest(http.MethodPost, "/ping", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", recorder.Code)
	}
}
