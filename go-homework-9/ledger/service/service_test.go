package service

import (
	"context"
	"testing"

	"ledger/domain"
)

type fakeRepository struct {
	budgets  map[string]domain.Budget
	expenses []domain.Transaction
	nextID   int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{budgets: make(map[string]domain.Budget), expenses: []domain.Transaction{}, nextID: 1}
}

func (f *fakeRepository) UpsertBudget(_ context.Context, b domain.Budget) error {
	f.budgets[b.Category] = b
	return nil
}
func (f *fakeRepository) GetBudgetByCategory(_ context.Context, category string) (domain.Budget, error) {
	b, ok := f.budgets[category]
	if !ok {
		return domain.Budget{}, domain.ErrBudgetNotFound
	}
	return b, nil
}
func (f *fakeRepository) ListBudgets(context.Context) ([]domain.Budget, error) {
	items := make([]domain.Budget, 0, len(f.budgets))
	for _, b := range f.budgets {
		items = append(items, b)
	}
	return items, nil
}
func (f *fakeRepository) CreateTransaction(_ context.Context, tx domain.Transaction) (domain.Transaction, error) {
	tx.ID = f.nextID
	f.nextID++
	f.expenses = append(f.expenses, tx)
	return tx, nil
}
func (f *fakeRepository) ListTransactions(context.Context) ([]domain.Transaction, error) {
	return append([]domain.Transaction(nil), f.expenses...), nil
}
func (f *fakeRepository) SumByCategory(_ context.Context, category string) (float64, error) {
	var total float64
	for _, tx := range f.expenses {
		if tx.Category == category {
			total += tx.Amount
		}
	}
	return total, nil
}
func (f *fakeRepository) ListExpenseCategories(_ context.Context, from, to string) ([]string, error) {
	seen := make(map[string]bool)
	categories := make([]string, 0)
	for _, tx := range f.expenses {
		if tx.Date >= from && tx.Date <= to && !seen[tx.Category] {
			seen[tx.Category] = true
			categories = append(categories, tx.Category)
		}
	}
	return categories, nil
}
func (f *fakeRepository) SumExpensesByCategory(_ context.Context, category, from, to string) (float64, error) {
	var total float64
	for _, tx := range f.expenses {
		if tx.Category == category && tx.Date >= from && tx.Date <= to {
			total += tx.Amount
		}
	}
	return total, nil
}
func (f *fakeRepository) GetReportSummary(context.Context, string, string) (domain.ReportSummary, error) {
	return domain.ReportSummary{}, nil
}

func TestAddTransactionEnforcesBudget(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepository()
	svc := New(repo, nil)

	if err := svc.SetBudget(ctx, domain.Budget{Category: "food", Limit: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 60, Category: "food"}); err != nil {
		t.Fatalf("first transaction should be accepted: %v", err)
	}
	if _, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 50, Category: "food"}); err != domain.ErrBudgetExceeded {
		t.Fatalf("expected ErrBudgetExceeded, got %v", err)
	}
	items, err := svc.ListTransactions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one saved transaction, got %d", len(items))
	}
}

func TestAddTransactionValidatesBeforeRepository(t *testing.T) {
	svc := New(newFakeRepository(), nil)
	if _, err := svc.AddTransaction(context.Background(), domain.Transaction{Amount: 0, Category: "food"}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestGetReportSummaryAggregatesCategories(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepository()
	svc := New(repo, nil)

	if _, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 20, Category: "food", Date: "2026-11-10"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 15, Category: "transport", Date: "2026-11-11"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 5, Category: "food", Date: "2026-11-12"}); err != nil {
		t.Fatal(err)
	}

	report, err := svc.GetReportSummary(ctx, "2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatalf("GetReportSummary() error = %v", err)
	}
	if report.Total != 40 {
		t.Fatalf("expected total 40, got %v", report.Total)
	}
	if report.ByCategory["food"] != 25 || report.ByCategory["transport"] != 15 {
		t.Fatalf("unexpected category totals: %#v", report.ByCategory)
	}
}

func TestGetReportSummaryReturnsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := New(newFakeRepository(), nil)
	_, err := svc.GetReportSummary(ctx, "2026-11-01", "2026-11-30")
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}
