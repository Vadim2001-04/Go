package main

import (
	"errors"
	"time"
)

// Transaction represents a financial transaction.
type Transaction struct {
	ID          int     `json:"id"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Date        string  `json:"date"`
}

// transactions stores accepted transactions in memory.
var transactions []Transaction

// AddTransaction validates a transaction and checks its category budget.
func AddTransaction(tx Transaction) error {
	if tx.Amount <= 0 {
		return errors.New("transaction amount must be greater than zero")
	}
	if tx.Category == "" {
		return errors.New("transaction category cannot be empty")
	}

	if budget, exists := budgets[tx.Category]; exists {
		var spent float64
		for _, existing := range transactions {
			if existing.Category == tx.Category {
				spent += existing.Amount
			}
		}

		if spent+tx.Amount > budget.Limit {
			return errors.New("budget exceeded")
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
