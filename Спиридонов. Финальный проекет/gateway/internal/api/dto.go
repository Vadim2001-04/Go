package api

type CreateTransactionRequest struct {
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}
type TransactionResponse struct {
	ID          int64   `json:"id"`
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
	ID       int64   `json:"id,omitempty"`
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}
type BudgetProgress struct {
	Limit   float64 `json:"limit"`
	Spent   float64 `json:"spent"`
	Percent float64 `json:"percent"`
}
type ReportSummaryResponse struct {
	From           string                    `json:"from"`
	To             string                    `json:"to"`
	Total          float64                   `json:"total"`
	ByCategory     map[string]float64        `json:"by_category"`
	BudgetProgress map[string]BudgetProgress `json:"budget_progress"`
}
type BulkImportResponse struct {
	Accepted int32                 `json:"accepted"`
	Rejected int32                 `json:"rejected"`
	Errors   []BulkImportItemError `json:"errors"`
}
type BulkImportItemError struct {
	Index int32  `json:"index"`
	Error string `json:"error"`
}
type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type AuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}
