package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	ledgerv1 "ledger/gen/ledger/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Handler struct{ ledger ledgerv1.LedgerServiceClient }

func NewHandler(client ledgerv1.LedgerServiceClient) *Handler { return &Handler{ledger: client} }

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, errorResponse{Error: message})
}
func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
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
func grpcHTTPStatus(err error) int {
	switch status.Code(err) {
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.FailedPrecondition, codes.Aborted:
		return http.StatusConflict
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
	mux.HandleFunc("/api/transactions", h.transactions)
	mux.HandleFunc("/api/transactions/bulk", h.bulkTransactions)
	mux.HandleFunc("/api/budgets", h.budgets)
	mux.HandleFunc("/api/reports/summary", h.reportSummary)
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
		writeError(w, http.StatusServiceUnavailable, "Ledger is not ready")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "ready")
}
func (h *Handler) transactions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req CreateTransactionRequest
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, 400, "invalid JSON request: "+err.Error())
			return
		}
		tx, err := h.ledger.AddTransaction(r.Context(), &ledgerv1.CreateTransactionRequest{Amount: req.Amount, Category: req.Category, Description: req.Description, Date: req.Date})
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		writeJSON(w, 201, TransactionResponse{ID: tx.Id, Amount: tx.Amount, Category: tx.Category, Description: tx.Description, Date: tx.Date})
	case http.MethodGet:
		result, err := h.ledger.ListTransactions(r.Context(), &emptypb.Empty{})
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		items := make([]TransactionResponse, 0, len(result.Transactions))
		for _, tx := range result.Transactions {
			items = append(items, TransactionResponse{ID: tx.Id, Amount: tx.Amount, Category: tx.Category, Description: tx.Description, Date: tx.Date})
		}
		writeJSON(w, 200, items)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, 405, "method not allowed")
	}
}
func (h *Handler) budgets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req CreateBudgetRequest
		if err := decodeJSON(r, &req); err != nil {
			writeError(w, 400, "invalid JSON request: "+err.Error())
			return
		}
		b, err := h.ledger.SetBudget(r.Context(), &ledgerv1.CreateBudgetRequest{Category: req.Category, Limit: req.Limit})
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		writeJSON(w, 201, BudgetResponse{ID: b.Id, Category: b.Category, Limit: b.Limit})
	case http.MethodGet:
		result, err := h.ledger.ListBudgets(r.Context(), &emptypb.Empty{})
		if err != nil {
			writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
			return
		}
		items := make([]BudgetResponse, 0, len(result.Budgets))
		for _, b := range result.Budgets {
			items = append(items, BudgetResponse{ID: b.Id, Category: b.Category, Limit: b.Limit})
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
	result, err := h.ledger.GetReportSummary(r.Context(), &ledgerv1.ReportSummaryRequest{From: from, To: to})
	if err != nil {
		writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
		return
	}
	writeJSON(w, 200, ReportSummaryResponse{From: from, To: to, Total: result.Total, ByCategory: result.Totals})
}
func (h *Handler) bulkTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, 405, "method not allowed")
		return
	}
	var requests []CreateTransactionRequest
	if err := decodeJSON(r, &requests); err != nil {
		writeError(w, 400, "invalid JSON request: "+err.Error())
		return
	}
	workers := 4
	if raw := r.URL.Query().Get("workers"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeError(w, 400, "workers must be a positive integer")
			return
		}
		workers = n
	}
	req := &ledgerv1.BulkImportRequest{Workers: int32(workers), Transactions: make([]*ledgerv1.CreateTransactionRequest, 0, len(requests))}
	for _, tx := range requests {
		req.Transactions = append(req.Transactions, &ledgerv1.CreateTransactionRequest{Amount: tx.Amount, Category: tx.Category, Description: tx.Description, Date: tx.Date})
	}
	result, err := h.ledger.BulkImportTransactions(r.Context(), req)
	if err != nil {
		writeError(w, grpcHTTPStatus(err), status.Convert(err).Message())
		return
	}
	response := BulkImportResponse{Accepted: result.Accepted, Rejected: result.Rejected, Errors: make([]BulkImportItemError, 0, len(result.Errors))}
	for _, item := range result.Errors {
		response.Errors = append(response.Errors, BulkImportItemError{Index: item.Index, Error: item.Error})
	}
	writeJSON(w, 200, response)
}
