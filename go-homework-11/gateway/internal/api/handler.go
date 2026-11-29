package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"ledger/domain"
	"ledger/service"
)

type Handler struct {
	service service.Service
}

func NewHandler(appService service.Service) *Handler {
	return &Handler{service: appService}
}

type errorResponse struct {
	Error string `json:"error"`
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
	mux.HandleFunc("/ping", h.ping)
	mux.HandleFunc("/api/transactions", h.transactions)
	mux.HandleFunc("/api/transactions/bulk", h.bulkTransactions)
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
		tx, err := h.service.AddTransaction(r.Context(), request.toDomain())
		if err != nil {
			switch {
			case errors.Is(err, domain.ErrBudgetExceeded):
				writeError(w, http.StatusConflict, "budget exceeded")
			case errors.Is(err, domain.ErrBudgetNotFound):
				writeError(w, http.StatusBadRequest, err.Error())
			default:
				if isValidationError(err) {
					writeError(w, http.StatusBadRequest, err.Error())
				} else {
					writeError(w, http.StatusInternalServerError, "could not save transaction")
				}
			}
			return
		}
		writeJSON(w, http.StatusCreated, transactionToResponse(tx))

	case http.MethodGet:
		items, err := h.service.ListTransactions(r.Context())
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
		if err := h.service.SetBudget(r.Context(), budget); err != nil {
			if isValidationError(err) {
				writeError(w, http.StatusBadRequest, err.Error())
			} else {
				writeError(w, http.StatusInternalServerError, "could not save budget")
			}
			return
		}
		writeJSON(w, http.StatusCreated, budgetToResponse(budget))

	case http.MethodGet:
		items, err := h.service.ListBudgets(r.Context())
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
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if _, err := time.Parse("2006-01-02", from); err != nil {
		writeError(w, http.StatusBadRequest, "from must use YYYY-MM-DD format")
		return
	}
	if _, err := time.Parse("2006-01-02", to); err != nil {
		writeError(w, http.StatusBadRequest, "to must use YYYY-MM-DD format")
		return
	}
	report, err := h.service.GetReportSummary(r.Context(), from, to)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			writeError(w, http.StatusGatewayTimeout, "request timeout")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ReportSummaryResponse{
		From: report.From, To: report.To, Total: report.Total, ByCategory: report.ByCategory,
	})
}

// Domain validation errors are currently returned as plain errors by entities.
func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return message == "transaction amount must be greater than zero" ||
		message == "transaction category cannot be empty" ||
		message == "transaction date must use YYYY-MM-DD format" ||
		message == "budget category cannot be empty" ||
		message == "budget limit must be greater than zero"
}

func (h *Handler) bulkTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var requests []CreateTransactionRequest
	if err := decodeJSON(r, &requests); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request: "+err.Error())
		return
	}

	workers := 4
	if raw := r.URL.Query().Get("workers"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusBadRequest, "workers must be a positive integer")
			return
		}
		workers = parsed
	}

	transactions := make([]domain.Transaction, len(requests))
	for i, request := range requests {
		transactions[i] = request.toDomain()
	}

	result, err := h.service.BulkImportTransactions(r.Context(), transactions, workers)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			writeError(w, http.StatusGatewayTimeout, "bulk import cancelled or timed out")
			return
		}
		writeError(w, http.StatusInternalServerError, "bulk import failed")
		return
	}

	// A partially successful import is still a completed request. The body
	// reports accepted/rejected counts and indexed validation/business errors.
	writeJSON(w, http.StatusOK, bulkImportToResponse(result))
}

func (h *Handler) ping(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "pong")
}
