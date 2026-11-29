package ledger

import (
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
			return fmt.Errorf("transaction date must use YYYY-MM-DD format")
		}
	}
	return nil
}

var transactions []Transaction

// AddTransaction validates, checks the category budget, and stores a transaction.
func AddTransaction(tx Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}

	if budget, exists := budgets[tx.Category]; exists {
		var spent float64
		for _, existing := range transactions {
			if existing.Category == tx.Category {
				spent += existing.Amount
			}
		}
		if spent+tx.Amount > budget.Limit {
			return ErrBudgetExceeded
		}
	}

	tx.ID = len(transactions) + 1
	if tx.Date == "" {
		tx.Date = time.Now().Format("2006-01-02")
	}
	transactions = append(transactions, tx)
	return nil
}

// ListTransactions returns a copy of all accepted transactions.
func ListTransactions() []Transaction {
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result
}
