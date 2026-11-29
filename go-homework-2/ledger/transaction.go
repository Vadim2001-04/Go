package main

import (
	"errors"
	"time"
)

// Transaction represents a financial transaction.
type Transaction struct {
	ID          int
	Amount      float64
	Category    string
	Description string
	Date        string
}

// transactions stores transactions in memory.
var transactions []Transaction

// AddTransaction validates and adds a transaction to the in-memory storage.
func AddTransaction(tx Transaction) error {
	if tx.Amount <= 0 {
		return errors.New("transaction amount must be greater than zero")
	}
	if tx.Category == "" {
		return errors.New("transaction category cannot be empty")
	}

	tx.ID = len(transactions) + 1
	if tx.Date == "" {
		tx.Date = time.Now().Format("2006-01-02")
	}

	transactions = append(transactions, tx)
	return nil
}

// ListTransactions returns a copy of all stored transactions.
func ListTransactions() []Transaction {
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result
}
