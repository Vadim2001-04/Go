package main

import (
	"fmt"
	"log"
)

func main() {
	fmt.Println("Ledger service started")

	samples := []Transaction{
		{
			Amount:      1500.50,
			Category:    "Food",
			Description: "Grocery shopping",
		},
		{
			Amount:      5000,
			Category:    "Transport",
			Description: "Taxi payment",
		},
		{
			Amount:      25000,
			Category:    "Entertainment",
			Description: "Game purchase",
		},
	}

	for _, tx := range samples {
		if err := AddTransaction(tx); err != nil {
			log.Fatalf("Could not add transaction: %v", err)
		}
	}

	fmt.Println("\nTransaction list:")
	for _, tx := range ListTransactions() {
		fmt.Printf(
			"ID: %d | Amount: %.2f | Category: %s | Description: %s | Date: %s\n",
			tx.ID,
			tx.Amount,
			tx.Category,
			tx.Description,
			tx.Date,
		)
	}
}
