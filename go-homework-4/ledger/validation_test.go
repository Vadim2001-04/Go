package main

import (
	"strings"
	"testing"
)

func resetLedgerState() {
	transactions = nil
	budgets = make(map[string]Budget)
}

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name string
		tx   Transaction
		wantErr bool
	}{
		{
			name: "valid transaction",
			tx: Transaction{Amount: 100, Category: "еда", Date: "2026-11-29"},
		},
		{
			name: "zero amount",
			tx: Transaction{Amount: 0, Category: "еда"},
			wantErr: true,
		},
		{
			name: "negative amount",
			tx: Transaction{Amount: -1, Category: "еда"},
			wantErr: true,
		},
		{
			name: "empty category",
			tx: Transaction{Amount: 100},
			wantErr: true,
		},
		{
			name: "invalid date",
			tx: Transaction{Amount: 100, Category: "еда", Date: "29-11-2026"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tx.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	if err := (Budget{Category: "еда", Limit: 5000}).Validate(); err != nil {
		t.Fatalf("valid budget returned error: %v", err)
	}
	if err := (Budget{Category: "", Limit: 5000}).Validate(); err == nil {
		t.Fatal("expected error for empty category")
	}
	if err := (Budget{Category: "еда", Limit: 0}).Validate(); err == nil {
		t.Fatal("expected error for zero limit")
	}
}

func TestCheckValidAcceptsDifferentTypes(t *testing.T) {
	values := []Validatable{
		Transaction{Amount: 100, Category: "еда"},
		Budget{Category: "еда", Limit: 5000},
	}

	for _, value := range values {
		if err := CheckValid(value); err != nil {
			t.Fatalf("CheckValid returned unexpected error: %v", err)
		}
	}
}

func TestSetBudgetAndAddTransactionValidation(t *testing.T) {
	resetLedgerState()

	if err := SetBudget(Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatal(err)
	}
	if err := AddTransaction(Transaction{Amount: 1500, Category: "еда"}); err != nil {
		t.Fatalf("valid transaction was rejected: %v", err)
	}

	err := AddTransaction(Transaction{Amount: 4000, Category: "еда"})
	if err == nil {
		t.Fatal("expected budget exceeded error")
	}
	if len(ListTransactions()) != 1 {
		t.Fatalf("rejected transaction must not be saved; got %d", len(ListTransactions()))
	}

	if err := AddTransaction(Transaction{Amount: 0, Category: "еда"}); err == nil {
		t.Fatal("expected transaction validation error")
	}
	if err := SetBudget(Budget{Category: "еда", Limit: -10}); err == nil {
		t.Fatal("expected budget validation error")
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
