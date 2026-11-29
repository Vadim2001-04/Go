package api

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	authv1 "auth/gen/auth/v1"
	apiauth "gateway/internal/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	ledgerv1 "ledger/gen/ledger/v1"
)

type Handler struct {
	ledger    ledgerv1.LedgerServiceClient
	auth      authv1.AuthServiceClient
	jwtSecret string
}

func NewHandler(ledger ledgerv1.LedgerServiceClient, authClient authv1.AuthServiceClient, jwtSecret string) *Handler {
	return &Handler{ledger: ledger, auth: authClient, jwtSecret: jwtSecret}
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, errorResponse{Error: message})
}
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("request body must contain only one JSON value")
		}
		return err
	}
	return nil
}
func writeDecodeError(w http.ResponseWriter, err error) {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
		return
	}
	writeError(w, http.StatusBadRequest, "invalid JSON request")
}

func grpcHTTPStatus(err error) int {
	switch status.Code(err) {
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.AlreadyExists, codes.FailedPrecondition, codes.Aborted:
		return http.StatusConflict
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.DeadlineExceeded, codes.Canceled:
		return http.StatusGatewayTimeout
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/ping", h.ping)
	mux.HandleFunc("/ready", h.ready)
	mux.HandleFunc("/api/auth/register", h.register)
	mux.HandleFunc("/api/auth/login", h.login)
	protected := func(handler http.HandlerFunc) http.Handler { return authMiddleware(h.jwtSecret, handler) }
	mux.Handle("/api/transactions", protected(h.transactions))
	mux.Handle("/api/transactions/bulk", protected(h.bulkTransactions))
	mux.Handle("/api/transactions/export.csv", protected(h.exportTransactionsCSV))
	mux.Handle("/api/transactions/import.csv", protected(h.importTransactionsCSV))
	mux.Handle("/api/budgets", protected(h.budgets))
	mux.Handle("/api/reports/summary", protected(h.reportSummary))
}
func authMiddleware(secret string, next http.Handler) http.Handler {
	return apiauth.Middleware(secret, next)
}
func (h *Handler) ping(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, 405, "method not allowed")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	_, _ = io.WriteString(w, "pong")
}
func (h *Handler) ready(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, 405, "method not allowed")
		return
	}
	if _, err := h.ledger.ListBudgets(r.Context(), &emptypb.Empty{}); err != nil {
		writeError(w, 503, "Ledger is not ready")
		return
	}
	if _, err := h.auth.Login(r.Context(), &authv1.LoginRequest{}); err != nil {
		if status.Code(err) != codes.Unauthenticated && status.Code(err) != codes.InvalidArgument {
			writeError(w, 503, "Auth is not ready")
			return
		}
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	_, _ = io.WriteString(w, "ready")
}
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, 405, "method not allowed")
		return
	}
	var req AuthRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	result, err := h.auth.Register(r.Context(), &authv1.RegisterRequest{Email: req.Email, Password: req.Password})
	if err != nil {
		writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
		return
	}
	writeJSON(w, 201, AuthResponse{AccessToken: result.AccessToken, TokenType: result.TokenType, ExpiresIn: result.ExpiresIn})
}
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, 405, "method not allowed")
		return
	}
	var req AuthRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	result, err := h.auth.Login(r.Context(), &authv1.LoginRequest{Email: req.Email, Password: req.Password})
	if err != nil {
		writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
		return
	}
	writeJSON(w, 200, AuthResponse{AccessToken: result.AccessToken, TokenType: result.TokenType, ExpiresIn: result.ExpiresIn})
}
func (h *Handler) transactions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req CreateTransactionRequest
		if err := decodeJSON(w, r, &req); err != nil {
			writeDecodeError(w, err)
			return
		}
		tx, err := h.ledger.AddTransaction(r.Context(), &ledgerv1.CreateTransactionRequest{Amount: req.Amount, Category: req.Category, Description: req.Description, Date: req.Date})
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		writeJSON(w, 201, transactionDTO(tx))
	case http.MethodGet:
		result, err := h.ledger.ListTransactions(r.Context(), &emptypb.Empty{})
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		items := make([]TransactionResponse, 0, len(result.Transactions))
		for _, tx := range result.Transactions {
			items = append(items, transactionDTO(tx))
		}
		writeJSON(w, 200, items)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, 405, "method not allowed")
	}
}
func transactionDTO(tx *ledgerv1.Transaction) TransactionResponse {
	return TransactionResponse{ID: tx.GetId(), Amount: tx.GetAmount(), Category: tx.GetCategory(), Description: tx.GetDescription(), Date: tx.GetDate()}
}
func (h *Handler) budgets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req CreateBudgetRequest
		if err := decodeJSON(w, r, &req); err != nil {
			writeDecodeError(w, err)
			return
		}
		b, err := h.ledger.SetBudget(r.Context(), &ledgerv1.CreateBudgetRequest{Category: req.Category, Limit: req.Limit})
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		writeJSON(w, 201, BudgetResponse{ID: b.GetId(), Category: b.GetCategory(), Limit: b.GetLimit()})
	case http.MethodGet:
		result, err := h.ledger.ListBudgets(r.Context(), &emptypb.Empty{})
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		items := make([]BudgetResponse, 0, len(result.Budgets))
		for _, b := range result.Budgets {
			items = append(items, BudgetResponse{ID: b.GetId(), Category: b.GetCategory(), Limit: b.GetLimit()})
		}
		writeJSON(w, 200, items)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, 405, "method not allowed")
	}
}
func (h *Handler) reportSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, 405, "method not allowed")
		return
	}
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if _, err := time.Parse("2006-01-02", from); err != nil {
		writeError(w, 400, "from must use YYYY-MM-DD format")
		return
	}
	if _, err := time.Parse("2006-01-02", to); err != nil {
		writeError(w, 400, "to must use YYYY-MM-DD format")
		return
	}
	report, err := h.ledger.GetReportSummary(r.Context(), &ledgerv1.ReportSummaryRequest{From: from, To: to})
	if err != nil {
		writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
		return
	}
	budgets, err := h.ledger.ListBudgets(r.Context(), &emptypb.Empty{})
	if err != nil {
		writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
		return
	}
	progress := make(map[string]BudgetProgress, len(budgets.Budgets))
	for _, b := range budgets.Budgets {
		spent := report.GetTotals()[b.GetCategory()]
		percent := 0.0
		if b.GetLimit() > 0 {
			percent = math.Round(spent/b.GetLimit()*10000) / 100
		}
		progress[b.GetCategory()] = BudgetProgress{Limit: b.GetLimit(), Spent: spent, Percent: percent}
	}
	writeJSON(w, 200, ReportSummaryResponse{From: from, To: to, Total: report.GetTotal(), ByCategory: report.GetTotals(), BudgetProgress: progress})
}
func (h *Handler) bulkTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, 405, "method not allowed")
		return
	}
	var requests []CreateTransactionRequest
	if err := decodeJSON(w, r, &requests); err != nil {
		writeDecodeError(w, err)
		return
	}
	workers := 4
	if raw := r.URL.Query().Get("workers"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 32 {
			writeError(w, 400, "workers must be between 1 and 32")
			return
		}
		workers = n
	}
	result, err := h.ledger.BulkImportTransactions(r.Context(), toBulkRequest(requests, workers))
	if err != nil {
		writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
		return
	}
	writeJSON(w, 200, bulkDTO(result))
}
func toBulkRequest(items []CreateTransactionRequest, workers int) *ledgerv1.BulkImportRequest {
	req := &ledgerv1.BulkImportRequest{Workers: int32(workers), Transactions: make([]*ledgerv1.CreateTransactionRequest, 0, len(items))}
	for _, tx := range items {
		req.Transactions = append(req.Transactions, &ledgerv1.CreateTransactionRequest{Amount: tx.Amount, Category: tx.Category, Description: tx.Description, Date: tx.Date})
	}
	return req
}
func bulkDTO(result *ledgerv1.BulkImportResponse) BulkImportResponse {
	out := BulkImportResponse{Accepted: result.GetAccepted(), Rejected: result.GetRejected(), Errors: make([]BulkImportItemError, 0, len(result.GetErrors()))}
	for _, item := range result.GetErrors() {
		out.Errors = append(out.Errors, BulkImportItemError{Index: item.GetIndex(), Error: item.GetError()})
	}
	return out
}
func (h *Handler) exportTransactionsCSV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, 405, "method not allowed")
		return
	}
	result, err := h.ledger.ListTransactions(r.Context(), &emptypb.Empty{})
	if err != nil {
		writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="cashcraft-transactions.csv"`)
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"amount", "category", "description", "date"})
	for _, tx := range result.GetTransactions() {
		_ = writer.Write([]string{strconv.FormatFloat(tx.GetAmount(), 'f', 2, 64), tx.GetCategory(), tx.GetDescription(), tx.GetDate()})
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return
	}
}
func (h *Handler) importTransactionsCSV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, 405, "method not allowed")
		return
	}
	if r.ContentLength > 10<<20 {
		writeError(w, 413, "CSV file is too large (maximum 10 MB)")
		return
	}
	body, readErr := io.ReadAll(http.MaxBytesReader(w, r.Body, 10<<20))
	if readErr != nil {
		writeError(w, 413, "CSV file is too large or could not be read")
		return
	}
	reader := csv.NewReader(strings.NewReader(string(body)))
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		writeError(w, 400, "CSV header is required")
		return
	}
	expected := []string{"amount", "category", "description", "date"}
	if len(header) != len(expected) {
		writeError(w, 400, "CSV header must be amount,category,description,date")
		return
	}
	for i := range expected {
		if strings.TrimSpace(strings.ToLower(header[i])) != expected[i] {
			writeError(w, 400, "CSV header must be amount,category,description,date")
			return
		}
	}

	items := make([]CreateTransactionRequest, 0)
	originalIndexes := make([]int32, 0)
	parseErrors := make([]BulkImportItemError, 0)
	rowIndex := int32(0)
	for {
		record, readErr := reader.Read()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			writeError(w, 400, "CSV contains malformed quoting or invalid encoding")
			return
		}
		if rowIndex >= 5000 {
			writeError(w, 413, "CSV file contains more than 5000 transactions")
			return
		}
		if len(record) != 4 {
			parseErrors = append(parseErrors, BulkImportItemError{Index: rowIndex, Error: "row must contain four columns"})
			rowIndex++
			continue
		}
		amount, parseErr := strconv.ParseFloat(strings.TrimSpace(record[0]), 64)
		if parseErr != nil || amount <= 0 {
			parseErrors = append(parseErrors, BulkImportItemError{Index: rowIndex, Error: "amount must be a positive number"})
			rowIndex++
			continue
		}
		items = append(items, CreateTransactionRequest{
			Amount: amount, Category: strings.TrimSpace(record[1]),
			Description: strings.TrimSpace(record[2]), Date: strings.TrimSpace(record[3]),
		})
		originalIndexes = append(originalIndexes, rowIndex)
		rowIndex++
	}

	response := BulkImportResponse{
		Rejected: int32(len(parseErrors)),
		Errors:   append([]BulkImportItemError(nil), parseErrors...),
	}
	if len(items) > 0 {
		result, err := h.ledger.BulkImportTransactions(r.Context(), toBulkRequest(items, 4))
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		response.Accepted = result.GetAccepted()
		response.Rejected += result.GetRejected()
		for _, item := range result.GetErrors() {
			index := int(item.GetIndex())
			if index >= 0 && index < len(originalIndexes) {
				response.Errors = append(response.Errors, BulkImportItemError{
					Index: originalIndexes[index], Error: item.GetError(),
				})
			}
		}
	}
	writeJSON(w, 200, response)
}
