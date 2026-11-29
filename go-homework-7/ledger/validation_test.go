package ledger

import "testing"

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{name: "valid", tx: Transaction{Amount: 10, Category: "food", Date: "2026-11-29"}},
		{name: "zero amount", tx: Transaction{Amount: 0, Category: "food"}, wantErr: true},
		{name: "negative amount", tx: Transaction{Amount: -1, Category: "food"}, wantErr: true},
		{name: "empty category", tx: Transaction{Amount: 10}, wantErr: true},
		{name: "invalid date", tx: Transaction{Amount: 10, Category: "food", Date: "29-11-2026"}, wantErr: true},
		{name: "date omitted", tx: Transaction{Amount: 10, Category: "food"}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.tx.Validate(); (err != nil) != tt.wantErr {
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
		{name: "valid", budget: Budget{Category: "food", Limit: 100}},
		{name: "zero limit", budget: Budget{Category: "food", Limit: 0}, wantErr: true},
		{name: "negative limit", budget: Budget{Category: "food", Limit: -1}, wantErr: true},
		{name: "empty category", budget: Budget{Category: "", Limit: 100}, wantErr: true},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.budget.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
