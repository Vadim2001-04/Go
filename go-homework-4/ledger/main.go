package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("Ledger service started")

	// Demonstrate interface-based validation with different concrete types.
	fmt.Println("Transaction validation:", CheckValid(Transaction{
		Amount:   100,
		Category: "еда",
	}))
	fmt.Println("Budget validation:", CheckValid(Budget{
		Category: "еда",
		Limit:    5000,
	}))

	// Load initial budgets from budgets.json.
	file, err := os.Open("budgets.json")
	if err != nil {
		log.Fatalf("Could not open budgets.json: %v", err)
	}
	defer file.Close()

	if err := LoadBudgets(bufio.NewReader(file)); err != nil {
		log.Fatalf("Could not load budgets: %v", err)
	}

	fmt.Println("\nBudgets loaded:")
	for category, budget := range budgets {
		fmt.Printf("- %s: %.2f (%s)\n", category, budget.Limit, budget.Period)
	}

	// This transaction is within the Food budget.
	addAndReport(Transaction{
		Amount:      1500,
		Category:    "еда",
		Description: "Покупка продуктов",
	})

	// This transaction would exceed the remaining Food budget.
	addAndReport(Transaction{
		Amount:      4000,
		Category:    "еда",
		Description: "Покупка сверх лимита",
	})

	// This transaction is within the Transport budget.
	addAndReport(Transaction{
		Amount:      500,
		Category:    "транспорт",
		Description: "Поездка на такси",
	})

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

func addAndReport(tx Transaction) {
	if err := AddTransaction(tx); err != nil {
		log.Printf("Transaction rejected: %v", err)
		return
	}

	fmt.Printf("Transaction in category %q added successfully\n", tx.Category)
}
