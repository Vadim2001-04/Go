package ledger

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrBudgetExceeded is returned when a transaction would exceed its category budget.
var ErrBudgetExceeded = errors.New("budget exceeded")

// Transaction represents a financial transaction.
type Transaction struct {
	ID          int     `json:"id"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

// Validate checks whether the transaction contains valid data.
func (tx Transaction) Validate() error {
	if tx.Amount <= 0 {
		return errors.New("transaction amount must be greater than zero")
	}
	if tx.Category == "" {
		return errors.New("transaction category cannot be empty")
	}
	if tx.Date != "" {
		if _, err := time.Parse("2006-01-02", tx.Date); err != nil {
			return errors.New("transaction date must use YYYY-MM-DD format")
		}
	}
	return nil
}

// AddTransaction validates the transaction, enforces the category budget,
// and persists the transaction in PostgreSQL.
func AddTransaction(tx Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}
	if db == nil {
		return errors.New("database is not initialized")
	}

	if tx.Date == "" {
		tx.Date = time.Now().Format("2006-01-02")
	}

	ctx := context.Background()
	sqlTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer sqlTx.Rollback()

	var limit float64
	err = sqlTx.QueryRowContext(ctx,
		`SELECT limit_amount FROM budgets WHERE category = $1 FOR UPDATE`,
		tx.Category,
	).Scan(&limit)

	switch {
	case err == nil:
		var spent float64
		if err := sqlTx.QueryRowContext(ctx,
			`SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE category = $1`,
			tx.Category,
		).Scan(&spent); err != nil {
			return fmt.Errorf("calculate category spending: %w", err)
		}
		if spent+tx.Amount > limit {
			return ErrBudgetExceeded
		}
	case errors.Is(err, ErrNoRows):
		// A category without a configured budget is allowed, as specified.
	default:
		return fmt.Errorf("find category budget: %w", err)
	}

	_, err = sqlTx.ExecContext(ctx,
		`INSERT INTO expenses (amount, category, description, date)
		 VALUES ($1, $2, $3, $4)`,
		tx.Amount, tx.Category, tx.Description, tx.Date,
	)
	if err != nil {
		return fmt.Errorf("insert transaction: %w", err)
	}

	if err := sqlTx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// ListTransactions returns transactions ordered from newest to oldest.
func ListTransactions() ([]Transaction, error) {
	if db == nil {
		return nil, errors.New("database is not initialized")
	}

	rows, err := db.Query(
		`SELECT id, amount, category, description, date
		 FROM expenses
		 ORDER BY date DESC, id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query transactions: %w", err)
	}
	defer rows.Close()

	result := make([]Transaction, 0)
	for rows.Next() {
		var tx Transaction
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Category, &tx.Description, &tx.Date); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		result = append(result, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}
	return result, nil
}
