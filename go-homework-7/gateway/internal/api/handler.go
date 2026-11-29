package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"ledger"
)

type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

type errorResponse struct {
	Error string `json:"error"`
}

type ReportSummaryResponse struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	Total      float64            `json:"total"`
	ByCategory map[string]float64 `json:"by_category"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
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

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/transactions", h.transactions)
	mux.HandleFunc("/api/budgets", h.budgets)
	mux.HandleFunc("/api/reports/summary", h.reportSummary)
}

func (h *Handler) transactions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var request CreateTransactionRequest
		if err := decodeJSON(r, &request); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON request: "+err.Error())
			return
		}
		tx := request.toDomain()
		if err := tx.Validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := ledger.AddTransaction(tx); err != nil {
			if errors.Is(err, ledger.ErrBudgetExceeded) {
				writeError(w, http.StatusConflict, "budget exceeded")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not save transaction")
			return
		}
		items, err := ledger.ListTransactions()
		if err != nil || len(items) == 0 {
			writeError(w, http.StatusInternalServerError, "could not read created transaction")
			return
		}
		writeJSON(w, http.StatusCreated, transactionToResponse(items[0]))

	case http.MethodGet:
		items, err := ledger.ListTransactions()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not list transactions")
			return
		}
		response := make([]TransactionResponse, 0, len(items))
		for _, tx := range items {
			response = append(response, transactionToResponse(tx))
		}
		writeJSON(w, http.StatusOK, response)

	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) budgets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var request CreateBudgetRequest
		if err := decodeJSON(r, &request); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON request: "+err.Error())
			return
		}
		budget := request.toDomain()
		if err := budget.Validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := ledger.SetBudget(budget); err != nil {
			writeError(w, http.StatusInternalServerError, "could not save budget")
			return
		}
		writeJSON(w, http.StatusCreated, budgetToResponse(budget))

	case http.MethodGet:
		items, err := ledger.ListBudgets()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not list budgets")
			return
		}
		response := make([]BudgetResponse, 0, len(items))
		for _, budget := range items {
			response = append(response, budgetToResponse(budget))
		}
		writeJSON(w, http.StatusOK, response)

	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) reportSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if _, err := time.Parse("2006-01-02", from); err != nil {
		writeError(w, http.StatusBadRequest, "from must use YYYY-MM-DD format")
		return
	}
	if _, err := time.Parse("2006-01-02", to); err != nil {
		writeError(w, http.StatusBadRequest, "to must use YYYY-MM-DD format")
		return
	}
	if from > to {
		writeError(w, http.StatusBadRequest, "from date must not be after to date")
		return
	}
	report, err := ledger.GetReportSummary(r.Context(), from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not build report summary")
		return
	}
	writeJSON(w, http.StatusOK, ReportSummaryResponse{
		From: report.From, To: report.To, Total: report.Total, ByCategory: report.ByCategory,
	})
}
