package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Ledger service started")

	// Load initial budgets from budgets.json.
	file, err := os.Open("budgets.json")
	if err != nil {
		log.Fatalf("Could not open budgets.json: %v", err)
	}
	defer file.Close()

	if err := LoadBudgets(bufio.NewReader(file)); err != nil {
		log.Fatalf("Could not load budgets: %v", err)
	}

	fmt.Println("Budgets loaded:")
	for category, budget := range budgets {
		fmt.Printf("- %s: %.2f (%s)\n", category, budget.Limit, budget.Period)
	}

	// Add a transaction within the Food budget.
	err = AddTransaction(Transaction{
		Amount:      1500,
		Category:    "еда",
		Description: "Покупка продуктов",
	})
	if err != nil {
		fmt.Println("Could not add transaction:", err)
	} else {
		fmt.Println("Transaction added successfully")
	}

	// This transaction exceeds the remaining Food budget and must be rejected.
	err = AddTransaction(Transaction{
		Amount:      4000,
		Category:    "еда",
		Description: "Большая покупка продуктов",
	})
	if err != nil {
		fmt.Println("Expected error while adding transaction:", err)
	} else {
		fmt.Println("Transaction added successfully")
	}

	// Add a transaction within the Transport budget.
	err = AddTransaction(Transaction{
		Amount:      500,
		Category:    "транспорт",
		Description: "Поездка на такси",
	})
	if err != nil {
		fmt.Println("Could not add transaction:", err)
	} else {
		fmt.Println("Transaction added successfully")
	}

	fmt.Println("\nAccepted transactions:")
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
