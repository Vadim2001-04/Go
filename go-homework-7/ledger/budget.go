package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
)

// Budget stores the spending limit for one category.
type Budget struct {
	ID       int     `json:"id,omitempty"`
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
	Period   string  `json:"period,omitempty"`
}

// Validate checks whether the budget contains valid data.
func (b Budget) Validate() error {
	if b.Category == "" {
		return errors.New("budget category cannot be empty")
	}
	if b.Limit <= 0 {
		return errors.New("budget limit must be greater than zero")
	}
	return nil
}

// SetBudget inserts a budget or updates the limit for an existing category.
func SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}
	if db == nil {
		return errors.New("database is not initialized")
	}

	_, err := db.ExecContext(context.Background(),
		`INSERT INTO budgets (category, limit_amount)
		 VALUES ($1, $2)
		 ON CONFLICT (category)
		 DO UPDATE SET limit_amount = EXCLUDED.limit_amount`,
		b.Category, b.Limit,
	)
	if err != nil {
		return fmt.Errorf("save budget: %w", err)
	}

	// The optional budget-list cache is not used; report cache keys are date-scoped.
	return nil
}

// ListBudgets returns all budgets ordered by category.
func ListBudgets() ([]Budget, error) {
	if db == nil {
		return nil, errors.New("database is not initialized")
	}

	rows, err := db.Query(
		`SELECT id, category, limit_amount FROM budgets ORDER BY category`,
	)
	if err != nil {
		return nil, fmt.Errorf("query budgets: %w", err)
	}
	defer rows.Close()

	result := make([]Budget, 0)
	for rows.Next() {
		var b Budget
		if err := rows.Scan(&b.ID, &b.Category, &b.Limit); err != nil {
			return nil, fmt.Errorf("scan budget: %w", err)
		}
		result = append(result, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate budgets: %w", err)
	}
	return result, nil
}

// LoadBudgets reads a JSON array of budgets and persists each one.
func LoadBudgets(r io.Reader) error {
	var loaded []Budget
	if err := json.NewDecoder(r).Decode(&loaded); err != nil {
		return fmt.Errorf("decode budgets JSON: %w", err)
	}
	for _, budget := range loaded {
		if err := SetBudget(budget); err != nil {
			return fmt.Errorf("load budget for category %q: %w", budget.Category, err)
		}
	}
	return nil
}

// sortBudgets is kept as a small helper for deterministic report/test output.
func sortBudgets(items []Budget) {
	sort.Slice(items, func(i, j int) bool {
		return items[i].Category < items[j].Category
	})
}
