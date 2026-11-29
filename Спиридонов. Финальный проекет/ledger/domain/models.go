package domain

import (
	"errors"
	"time"
)

var (
	ErrBudgetExceeded = errors.New("budget exceeded")
	ErrBudgetNotFound = errors.New("budget not found")
	ErrUserRequired   = errors.New("authenticated user is required")
)

type Validatable interface {
	Validate() error
}

type Transaction struct {
	ID          int     `json:"id"`
	UserID      string  `json:"-"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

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

type Budget struct {
	ID       int     `json:"id,omitempty"`
	UserID   string  `json:"-"`
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
	Period   string  `json:"period,omitempty"`
}

func (b Budget) Validate() error {
	if b.Category == "" {
		return errors.New("budget category cannot be empty")
	}
	if b.Limit <= 0 {
		return errors.New("budget limit must be greater than zero")
	}
	return nil
}

type ReportSummary struct {
	From       string             `json:"from"`
	To         string             `json:"to"`
	Total      float64            `json:"total"`
	ByCategory map[string]float64 `json:"by_category"`
}

// ImportItemError describes a rejected item in a bulk transaction import.
type ImportItemError struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}

// BulkImportResult is the aggregate result returned by a worker-pool import.
type BulkImportResult struct {
	Accepted int               `json:"accepted"`
	Rejected int               `json:"rejected"`
	Errors   []ImportItemError `json:"errors"`
}
