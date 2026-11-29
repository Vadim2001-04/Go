package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"ledger/domain"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) UpsertBudget(ctx context.Context, b domain.Budget) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO budgets (category, limit_amount)
		 VALUES ($1, $2)
		 ON CONFLICT (category)
		 DO UPDATE SET limit_amount = EXCLUDED.limit_amount`,
		b.Category, b.Limit,
	)
	if err != nil {
		return fmt.Errorf("upsert budget: %w", err)
	}
	return nil
}

func (r *Repository) GetBudgetByCategory(ctx context.Context, category string) (domain.Budget, error) {
	var b domain.Budget
	err := r.db.QueryRowContext(ctx,
		`SELECT id, category, limit_amount FROM budgets WHERE category = $1`,
		category,
	).Scan(&b.ID, &b.Category, &b.Limit)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Budget{}, domain.ErrBudgetNotFound
	}
	if err != nil {
		return domain.Budget{}, fmt.Errorf("get budget: %w", err)
	}
	return b, nil
}

func (r *Repository) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, category, limit_amount FROM budgets ORDER BY category`)
	if err != nil {
		return nil, fmt.Errorf("list budgets: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Budget, 0)
	for rows.Next() {
		var b domain.Budget
		if err := rows.Scan(&b.ID, &b.Category, &b.Limit); err != nil {
			return nil, fmt.Errorf("scan budget: %w", err)
		}
		items = append(items, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate budgets: %w", err)
	}
	return items, nil
}

func (r *Repository) CreateTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO expenses (amount, category, description, date)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		tx.Amount, tx.Category, tx.Description, tx.Date,
	).Scan(&tx.ID)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("insert transaction: %w", err)
	}
	return tx, nil
}

func (r *Repository) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, amount, category, description, date
		 FROM expenses ORDER BY date DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Transaction, 0)
	for rows.Next() {
		var tx domain.Transaction
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Category, &tx.Description, &tx.Date); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		items = append(items, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}
	return items, nil
}

func (r *Repository) SumByCategory(ctx context.Context, category string) (float64, error) {
	var total float64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE category = $1`,
		category,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum expenses by category: %w", err)
	}
	return total, nil
}

// ListExpenseCategories returns the distinct categories that have expenses in the period.
func (r *Repository) ListExpenseCategories(ctx context.Context, from, to string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT DISTINCT category
		 FROM expenses
		 WHERE date >= $1 AND date <= $2
		 ORDER BY category`,
		from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("list expense categories: %w", err)
	}
	defer rows.Close()

	categories := make([]string, 0)
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, fmt.Errorf("scan expense category: %w", err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expense categories: %w", err)
	}
	return categories, nil
}

// SumExpensesByCategory calculates the total for one category and date range.
func (r *Repository) SumExpensesByCategory(ctx context.Context, category, from, to string) (float64, error) {
	var total float64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE category = $1 AND date >= $2 AND date <= $3`,
		category, from, to,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum expenses for category %q: %w", category, err)
	}
	return total, nil
}

func (r *Repository) GetReportSummary(ctx context.Context, from, to string) (domain.ReportSummary, error) {
	report := domain.ReportSummary{
		From: from, To: to, ByCategory: make(map[string]float64),
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT category, COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE date >= $1 AND date <= $2
		 GROUP BY category ORDER BY category`,
		from, to,
	)
	if err != nil {
		return domain.ReportSummary{}, fmt.Errorf("query report summary: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var category string
		var amount float64
		if err := rows.Scan(&category, &amount); err != nil {
			return domain.ReportSummary{}, fmt.Errorf("scan report row: %w", err)
		}
		report.ByCategory[category] = amount
		report.Total += amount
	}
	if err := rows.Err(); err != nil {
		return domain.ReportSummary{}, fmt.Errorf("iterate report rows: %w", err)
	}
	return report, nil
}
