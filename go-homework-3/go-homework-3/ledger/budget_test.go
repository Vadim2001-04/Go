package main

import (
	"strings"
	"testing"
)

func resetLedgerState() {
	transactions = nil
	budgets = make(map[string]Budget)
}

func TestSetBudget(t *testing.T) {
	resetLedgerState()

	if err := SetBudget(Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatalf("SetBudget returned unexpected error: %v", err)
	}
	if got := budgets["еда"].Limit; got != 5000 {
		t.Fatalf("expected limit 5000, got %v", got)
	}

	if err := SetBudget(Budget{Category: "еда", Limit: 7000}); err != nil {
		t.Fatalf("updating budget returned unexpected error: %v", err)
	}
	if got := budgets["еда"].Limit; got != 7000 {
		t.Fatalf("expected updated limit 7000, got %v", got)
	}
}

func TestAddTransactionWithinBudget(t *testing.T) {
	resetLedgerState()
	if err := SetBudget(Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatal(err)
	}

	err := AddTransaction(Transaction{Amount: 1500, Category: "еда"})
	if err != nil {
		t.Fatalf("expected transaction to be accepted, got: %v", err)
	}
	if len(ListTransactions()) != 1 {
		t.Fatalf("expected one saved transaction, got %d", len(ListTransactions()))
	}
}

func TestAddTransactionExceedingBudget(t *testing.T) {
	resetLedgerState()
	if err := SetBudget(Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatal(err)
	}
	if err := AddTransaction(Transaction{Amount: 4000, Category: "еда"}); err != nil {
		t.Fatal(err)
	}

	err := AddTransaction(Transaction{Amount: 1500, Category: "еда"})
	if err == nil {
		t.Fatal("expected budget exceeded error")
	}
	if len(ListTransactions()) != 1 {
		t.Fatalf("rejected transaction must not be saved; got %d transactions", len(ListTransactions()))
	}
}

func TestLoadBudgets(t *testing.T) {
	resetLedgerState()

	input := `[
		{"category":"еда","limit":5000,"period":"month"},
		{"category":"транспорт","limit":3000,"period":"month"}
	]`

	if err := LoadBudgets(strings.NewReader(input)); err != nil {
		t.Fatalf("LoadBudgets returned unexpected error: %v", err)
	}
	if len(budgets) != 2 {
		t.Fatalf("expected 2 budgets, got %d", len(budgets))
	}
}

func TestLoadBudgetsInvalidJSON(t *testing.T) {
	resetLedgerState()

	if err := LoadBudgets(strings.NewReader("{invalid json")); err == nil {
		t.Fatal("expected JSON parsing error")
	}
}
