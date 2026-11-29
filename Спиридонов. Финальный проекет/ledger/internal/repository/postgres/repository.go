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

func New(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) UpsertBudget(ctx context.Context, b domain.Budget) error {
	dbTx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin budget transaction: %w", err)
	}
	defer dbTx.Rollback()

	if _, err := dbTx.ExecContext(ctx,
		`SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
		b.UserID, b.Category,
	); err != nil {
		return fmt.Errorf("lock budget category: %w", err)
	}
	_, err = dbTx.ExecContext(ctx,
		`INSERT INTO budgets (user_id, category, limit_amount)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (user_id, category)
		 DO UPDATE SET limit_amount = EXCLUDED.limit_amount`,
		b.UserID, b.Category, b.Limit,
	)
	if err != nil {
		return fmt.Errorf("upsert budget: %w", err)
	}
	if err := dbTx.Commit(); err != nil {
		return fmt.Errorf("commit budget transaction: %w", err)
	}
	return nil
}

func (r *Repository) GetBudgetByCategory(ctx context.Context, userID, category string) (domain.Budget, error) {
	var b domain.Budget
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, category, limit_amount
		 FROM budgets WHERE user_id = $1 AND category = $2`,
		userID, category,
	).Scan(&b.ID, &b.UserID, &b.Category, &b.Limit)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Budget{}, domain.ErrBudgetNotFound
	}
	if err != nil {
		return domain.Budget{}, fmt.Errorf("get budget: %w", err)
	}
	return b, nil
}

func (r *Repository) ListBudgets(ctx context.Context, userID string) ([]domain.Budget, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, category, limit_amount
		 FROM budgets WHERE user_id = $1 ORDER BY category`, userID)
	if err != nil {
		return nil, fmt.Errorf("list budgets: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Budget, 0)
	for rows.Next() {
		var b domain.Budget
		if err := rows.Scan(&b.ID, &b.UserID, &b.Category, &b.Limit); err != nil {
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
	return r.CreateTransactionWithBudget(ctx, tx)
}

// CreateTransactionWithBudget serializes writes for the same user/category.
// The budget check and insert are atomic, so simultaneous requests cannot both
// pass a stale SUM() result and exceed the configured limit.
func (r *Repository) CreateTransactionWithBudget(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	dbTx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer dbTx.Rollback()

	if _, err := dbTx.ExecContext(ctx,
		`SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,
		tx.UserID, tx.Category,
	); err != nil {
		return domain.Transaction{}, fmt.Errorf("lock budget category: %w", err)
	}

	var limit float64
	err = dbTx.QueryRowContext(ctx,
		`SELECT limit_amount FROM budgets WHERE user_id = $1 AND category = $2`,
		tx.UserID, tx.Category,
	).Scan(&limit)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return domain.Transaction{}, fmt.Errorf("read budget limit: %w", err)
	}
	if err == nil {
		var spent float64
		if err := dbTx.QueryRowContext(ctx,
			`SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE user_id = $1 AND category = $2`,
			tx.UserID, tx.Category,
		).Scan(&spent); err != nil {
			return domain.Transaction{}, fmt.Errorf("sum category expenses: %w", err)
		}
		if spent+tx.Amount > limit {
			return domain.Transaction{}, domain.ErrBudgetExceeded
		}
	}

	err = dbTx.QueryRowContext(ctx,
		`INSERT INTO expenses (user_id, amount, category, description, date)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		tx.UserID, tx.Amount, tx.Category, tx.Description, tx.Date,
	).Scan(&tx.ID)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("insert transaction: %w", err)
	}
	if err := dbTx.Commit(); err != nil {
		return domain.Transaction{}, fmt.Errorf("commit transaction: %w", err)
	}
	return tx, nil
}

func (r *Repository) ListTransactions(ctx context.Context, userID string) ([]domain.Transaction, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, amount, category, description, date
		 FROM expenses WHERE user_id = $1 ORDER BY date DESC, id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Transaction, 0)
	for rows.Next() {
		var tx domain.Transaction
		if err := rows.Scan(&tx.ID, &tx.UserID, &tx.Amount, &tx.Category, &tx.Description, &tx.Date); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		items = append(items, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}
	return items, nil
}

func (r *Repository) SumByCategory(ctx context.Context, userID, category string) (float64, error) {
	var total float64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0)
		 FROM expenses WHERE user_id = $1 AND category = $2`, userID, category,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum expenses by category: %w", err)
	}
	return total, nil
}

func (r *Repository) ListExpenseCategories(ctx context.Context, userID, from, to string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT DISTINCT category
		 FROM expenses
		 WHERE user_id = $1 AND date >= $2 AND date <= $3
		 ORDER BY category`, userID, from, to)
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

func (r *Repository) SumExpensesByCategory(ctx context.Context, userID, category, from, to string) (float64, error) {
	var total float64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE user_id = $1 AND category = $2 AND date >= $3 AND date <= $4`,
		userID, category, from, to,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum expenses for category %q: %w", category, err)
	}
	return total, nil
}

func (r *Repository) GetReportSummary(ctx context.Context, userID, from, to string) (domain.ReportSummary, error) {
	report := domain.ReportSummary{From: from, To: to, ByCategory: make(map[string]float64)}
	rows, err := r.db.QueryContext(ctx,
		`SELECT category, COALESCE(SUM(amount), 0)
		 FROM expenses
		 WHERE user_id = $1 AND date >= $2 AND date <= $3
		 GROUP BY category ORDER BY category`, userID, from, to)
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
