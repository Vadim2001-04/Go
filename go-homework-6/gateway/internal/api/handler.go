package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"ledger"
)

// Handler exposes Ledger operations through HTTP.
type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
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

// RegisterRoutes registers all API endpoints under /api.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/transactions", h.transactions)
	mux.HandleFunc("/api/budgets", h.budgets)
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
			// Validation was already performed above; remaining errors are unexpected.
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		created := ledger.ListTransactions()
		writeJSON(w, http.StatusCreated, transactionToResponse(created[len(created)-1]))

	case http.MethodGet:
		transactions := ledger.ListTransactions()
		response := make([]TransactionResponse, 0, len(transactions))
		for _, tx := range transactions {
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
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		writeJSON(w, http.StatusCreated, budgetToResponse(budget))

	case http.MethodGet:
		budgets := ledger.ListBudgets()
		response := make([]BudgetResponse, 0, len(budgets))
		for _, budget := range budgets {
			response = append(response, budgetToResponse(budget))
		}
		writeJSON(w, http.StatusOK, response)

	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
