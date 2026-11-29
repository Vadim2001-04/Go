package ledger

import (
	"errors"
	"testing"
)

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{
			name: "valid transaction",
			tx:   Transaction{Amount: 100, Category: "еда", Date: "2026-11-29"},
		},
		{
			name:    "zero amount",
			tx:      Transaction{Amount: 0, Category: "еда"},
			wantErr: true,
		},
		{
			name:    "negative amount",
			tx:      Transaction{Amount: -10, Category: "еда"},
			wantErr: true,
		},
		{
			name:    "empty category",
			tx:      Transaction{Amount: 100, Category: ""},
			wantErr: true,
		},
		{
			name:    "invalid date",
			tx:      Transaction{Amount: 100, Category: "еда", Date: "29-11-2026"},
			wantErr: true,
		},
		{
			name: "optional date omitted",
			tx:   Transaction{Amount: 100, Category: "еда"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tx.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	tests := []struct {
		name    string
		budget  Budget
		wantErr bool
	}{
		{name: "valid budget", budget: Budget{Category: "еда", Limit: 5000}},
		{name: "zero limit", budget: Budget{Category: "еда", Limit: 0}, wantErr: true},
		{name: "negative limit", budget: Budget{Category: "еда", Limit: -1}, wantErr: true},
		{name: "empty category", budget: Budget{Category: "", Limit: 5000}, wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			err := tt.budget.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAddTransactionBudgetRules(t *testing.T) {
	tests := []struct {
		name       string
		first      float64
		second     float64
		wantSecond bool
		wantCount  int
	}{
		{name: "transaction within budget", first: 1000, second: 1000, wantSecond: true, wantCount: 2},
		{name: "transaction exceeds budget", first: 4000, second: 1500, wantSecond: false, wantCount: 1},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			Reset()
			t.Cleanup(Reset)

			if err := SetBudget(Budget{Category: "еда", Limit: 5000}); err != nil {
				t.Fatal(err)
			}
			if err := AddTransaction(Transaction{Amount: tt.first, Category: "еда"}); err != nil {
				t.Fatalf("first transaction should be accepted: %v", err)
			}

			err := AddTransaction(Transaction{Amount: tt.second, Category: "еда"})
			if tt.wantSecond && err != nil {
				t.Fatalf("second transaction should be accepted: %v", err)
			}
			if !tt.wantSecond && !errors.Is(err, ErrBudgetExceeded) {
				t.Fatalf("expected ErrBudgetExceeded, got %v", err)
			}
			if got := len(ListTransactions()); got != tt.wantCount {
				t.Fatalf("transaction count = %d, want %d", got, tt.wantCount)
			}
		})
	}
}

func TestAddTransactionRejectsInvalidData(t *testing.T) {
	Reset()
	t.Cleanup(Reset)

	err := AddTransaction(Transaction{Amount: 0, Category: "еда"})
	if err == nil {
		t.Fatal("expected validation error")
	}
	if got := len(ListTransactions()); got != 0 {
		t.Fatalf("invalid transaction was stored; count = %d", got)
	}
}

func TestSetBudgetAndReset(t *testing.T) {
	Reset()
	t.Cleanup(Reset)

	if err := SetBudget(Budget{Category: "еда", Limit: 5000}); err != nil {
		t.Fatal(err)
	}
	if len(ListBudgets()) != 1 {
		t.Fatalf("expected one budget, got %d", len(ListBudgets()))
	}

	Reset()
	if len(ListBudgets()) != 0 || len(ListTransactions()) != 0 {
		t.Fatal("Reset must clear budgets and transactions")
	}
}
