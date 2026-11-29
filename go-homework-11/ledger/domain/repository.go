package domain

import "context"

// BudgetRepository describes the persistence operations required for budgets.
type BudgetRepository interface {
	UpsertBudget(ctx context.Context, budget Budget) error
	GetBudgetByCategory(ctx context.Context, category string) (Budget, error)
	ListBudgets(ctx context.Context) ([]Budget, error)
}

// ExpenseRepository describes the persistence operations required for expenses.
type ExpenseRepository interface {
	CreateTransaction(ctx context.Context, tx Transaction) (Transaction, error)
	ListTransactions(ctx context.Context) ([]Transaction, error)
	SumByCategory(ctx context.Context, category string) (float64, error)
}

// ReportRepository provides the aggregation needed by the reporting use case.
type ReportRepository interface {
	ListExpenseCategories(ctx context.Context, from, to string) ([]string, error)
	SumExpensesByCategory(ctx context.Context, category, from, to string) (float64, error)
	GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error)
}

// Repository is the application-facing aggregate of the required data contracts.
type Repository interface {
	BudgetRepository
	ExpenseRepository
	ReportRepository
}
