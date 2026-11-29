package api

import "ledger/domain"

type CreateTransactionRequest struct {
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

type TransactionResponse struct {
	ID          int     `json:"id"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

type CreateBudgetRequest struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

type BudgetResponse struct {
	ID       int     `json:"id,omitempty"`
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

type ReportSummaryResponse struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	Total      float64            `json:"total"`
	ByCategory map[string]float64 `json:"by_category"`
}

func (r CreateTransactionRequest) toDomain() domain.Transaction {
	return domain.Transaction{Amount: r.Amount, Category: r.Category, Description: r.Description, Date: r.Date}
}

func transactionToResponse(tx domain.Transaction) TransactionResponse {
	return TransactionResponse{ID: tx.ID, Amount: tx.Amount, Category: tx.Category, Description: tx.Description, Date: tx.Date}
}

func (r CreateBudgetRequest) toDomain() domain.Budget {
	return domain.Budget{Category: r.Category, Limit: r.Limit}
}

func budgetToResponse(b domain.Budget) BudgetResponse {
	return BudgetResponse{ID: b.ID, Category: b.Category, Limit: b.Limit}
}

type BulkImportResponse struct {
	Accepted int                      `json:"accepted"`
	Rejected int                      `json:"rejected"`
	Errors   []domain.ImportItemError `json:"errors"`
}

func bulkImportToResponse(result domain.BulkImportResult) BulkImportResponse {
	return BulkImportResponse{
		Accepted: result.Accepted,
		Rejected: result.Rejected,
		Errors:   result.Errors,
	}
}
