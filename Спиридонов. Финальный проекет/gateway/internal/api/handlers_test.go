package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authv1 "auth/gen/auth/v1"
	"auth/token"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	ledgerv1 "ledger/gen/ledger/v1"
)

const testJWTSecret = "cashcraft-test-secret-with-more-than-32-characters"

type fakeLedger struct {
	addErr       error
	bulkErr      error
	transactions []*ledgerv1.Transaction
	budgets      []*ledgerv1.Budget
	report       *ledgerv1.ReportSummaryResponse
	bulk         *ledgerv1.BulkImportResponse
}

func (f *fakeLedger) AddTransaction(_ context.Context, in *ledgerv1.CreateTransactionRequest, _ ...grpc.CallOption) (*ledgerv1.Transaction, error) {
	if f.addErr != nil {
		return nil, f.addErr
	}
	return &ledgerv1.Transaction{Id: 1, Amount: in.Amount, Category: in.Category, Description: in.Description, Date: in.Date}, nil
}
func (f *fakeLedger) ListTransactions(context.Context, *emptypb.Empty, ...grpc.CallOption) (*ledgerv1.ListTransactionsResponse, error) {
	return &ledgerv1.ListTransactionsResponse{Transactions: f.transactions}, nil
}
func (f *fakeLedger) SetBudget(_ context.Context, in *ledgerv1.CreateBudgetRequest, _ ...grpc.CallOption) (*ledgerv1.Budget, error) {
	return &ledgerv1.Budget{Id: 1, Category: in.Category, Limit: in.Limit}, nil
}
func (f *fakeLedger) ListBudgets(context.Context, *emptypb.Empty, ...grpc.CallOption) (*ledgerv1.ListBudgetsResponse, error) {
	return &ledgerv1.ListBudgetsResponse{Budgets: f.budgets}, nil
}
func (f *fakeLedger) GetReportSummary(context.Context, *ledgerv1.ReportSummaryRequest, ...grpc.CallOption) (*ledgerv1.ReportSummaryResponse, error) {
	if f.report == nil {
		return &ledgerv1.ReportSummaryResponse{Totals: map[string]float64{}}, nil
	}
	return f.report, nil
}
func (f *fakeLedger) BulkImportTransactions(_ context.Context, in *ledgerv1.BulkImportRequest, _ ...grpc.CallOption) (*ledgerv1.BulkImportResponse, error) {
	if f.bulkErr != nil {
		return nil, f.bulkErr
	}
	if f.bulk != nil {
		return f.bulk, nil
	}
	return &ledgerv1.BulkImportResponse{Accepted: int32(len(in.Transactions))}, nil
}

type fakeAuth struct {
	response *authv1.AuthResponse
	err      error
}

func (f *fakeAuth) Register(context.Context, *authv1.RegisterRequest, ...grpc.CallOption) (*authv1.AuthResponse, error) {
	return f.response, f.err
}
func (f *fakeAuth) Login(context.Context, *authv1.LoginRequest, ...grpc.CallOption) (*authv1.AuthResponse, error) {
	return f.response, f.err
}

func testHandler(ledger *fakeLedger) *Handler {
	raw, _, err := token.Issue("user-1", "test@example.com", testJWTSecret, time.Hour)
	if err != nil {
		panic(err)
	}
	authClient := &fakeAuth{response: &authv1.AuthResponse{AccessToken: raw, TokenType: "Bearer", ExpiresIn: 3600}}
	return NewHandler(ledger, authClient, testJWTSecret)
}
func requestWithToken(method, path, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	raw, _, _ := token.Issue("user-1", "test@example.com", testJWTSecret, time.Hour)
	req.Header.Set("Authorization", "Bearer "+raw)
	return req
}
func serve(h *Handler, req *http.Request) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestPingEndpoint(t *testing.T) {
	h := NewHandler(nil, nil, testJWTSecret)
	rec := serve(h, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "pong" {
		t.Fatalf("unexpected ping response: %d %q", rec.Code, rec.Body.String())
	}
}
func TestPingEndpointRejectsOtherMethods(t *testing.T) {
	rec := serve(NewHandler(nil, nil, testJWTSecret), httptest.NewRequest(http.MethodPost, "/ping", nil))
	if rec.Code != 405 {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}
func TestProtectedEndpointRequiresJWT(t *testing.T) {
	rec := serve(testHandler(&fakeLedger{}), httptest.NewRequest(http.MethodGet, "/api/transactions", nil))
	if rec.Code != 401 {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}
func TestCreateTransaction(t *testing.T) {
	rec := serve(testHandler(&fakeLedger{}), requestWithToken(http.MethodPost, "/api/transactions", `{"amount":42.5,"category":"food","description":"lunch","date":"2026-11-29"}`))
	if rec.Code != 201 {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"category":"food"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}
func TestBudgetExceededMapsToConflict(t *testing.T) {
	h := testHandler(&fakeLedger{addErr: status.Error(codes.FailedPrecondition, "budget exceeded")})
	rec := serve(h, requestWithToken(http.MethodPost, "/api/transactions", `{"amount":100,"category":"food"}`))
	if rec.Code != 409 {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}
func TestRegisterAndLoginEndpoints(t *testing.T) {
	h := testHandler(&fakeLedger{})
	for _, path := range []string{"/api/auth/register", "/api/auth/login"} {
		rec := serve(h, httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"email":"test@example.com","password":"very-secure-password"}`)))
		if rec.Code != 200 && !(path == "/api/auth/register" && rec.Code == 201) {
			t.Fatalf("%s: unexpected status %d: %s", path, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"access_token"`) {
			t.Fatalf("%s: missing token", path)
		}
	}
}
func TestReportContainsBudgetProgress(t *testing.T) {
	ledger := &fakeLedger{
		report:  &ledgerv1.ReportSummaryResponse{Total: 250, Totals: map[string]float64{"food": 250}},
		budgets: []*ledgerv1.Budget{{Category: "food", Limit: 1000}},
	}
	rec := serve(testHandler(ledger), requestWithToken(http.MethodGet, "/api/reports/summary?from=2026-11-01&to=2026-11-30", ""))
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"percent":25`) {
		t.Fatalf("expected 25%% budget progress, got %s", rec.Body.String())
	}
}
func TestCSVExport(t *testing.T) {
	ledger := &fakeLedger{transactions: []*ledgerv1.Transaction{{Id: 1, Amount: 12.5, Category: "food", Description: "lunch", Date: "2026-11-29"}}}
	rec := serve(testHandler(ledger), requestWithToken(http.MethodGet, "/api/transactions/export.csv", ""))
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/csv") || !strings.Contains(rec.Body.String(), "food") {
		t.Fatalf("unexpected CSV response: %s", rec.Body.String())
	}
	if !strings.HasPrefix(rec.Body.String(), "amount,category,description,date") {
		t.Fatalf("exported CSV must use the same columns as import: %s", rec.Body.String())
	}
}
func TestCSVImportUsesBulkRPC(t *testing.T) {
	rec := serve(testHandler(&fakeLedger{}), requestWithToken(http.MethodPost, "/api/transactions/import.csv", "amount,category,description,date\n12.50,food,lunch,2026-11-29\n"))
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"accepted":1`) {
		t.Fatalf("unexpected import response: %s", rec.Body.String())
	}
}
func TestCSVImportRejectsBadHeader(t *testing.T) {
	rec := serve(testHandler(&fakeLedger{}), requestWithToken(http.MethodPost, "/api/transactions/import.csv", "sum,category,description,date\n1,food,x,2026-11-29\n"))
	if rec.Code != 400 {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCSVImportReportsInvalidRowsWithoutDiscardingValidRows(t *testing.T) {
	rec := serve(testHandler(&fakeLedger{}), requestWithToken(
		http.MethodPost,
		"/api/transactions/import.csv",
		"amount,category,description,date\nnot-a-number,food,bad,2026-11-29\n12.50,food,good,2026-11-29\n",
	))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"accepted":1`) || !strings.Contains(rec.Body.String(), `"rejected":1`) {
		t.Fatalf("expected one accepted and one rejected row, got %s", rec.Body.String())
	}
}
