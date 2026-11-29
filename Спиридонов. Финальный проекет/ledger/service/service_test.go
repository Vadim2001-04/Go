package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"ledger/domain"
)

type fakeRepository struct {
	mu       sync.Mutex
	budgets  map[string]domain.Budget
	expenses []domain.Transaction
	nextID   int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{budgets: make(map[string]domain.Budget), expenses: []domain.Transaction{}, nextID: 1}
}

func (f *fakeRepository) UpsertBudget(_ context.Context, b domain.Budget) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.budgets[b.UserID+":"+b.Category] = b
	return nil
}
func (f *fakeRepository) GetBudgetByCategory(_ context.Context, userID, category string) (domain.Budget, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.budgets[userID+":"+category]
	if !ok {
		return domain.Budget{}, domain.ErrBudgetNotFound
	}
	return b, nil
}
func (f *fakeRepository) ListBudgets(_ context.Context, userID string) ([]domain.Budget, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	items := make([]domain.Budget, 0, len(f.budgets))
	for _, b := range f.budgets {
		if b.UserID == userID {
			items = append(items, b)
		}
	}
	return items, nil
}
func (f *fakeRepository) CreateTransaction(_ context.Context, tx domain.Transaction) (domain.Transaction, error) {
	return f.CreateTransactionWithBudget(context.Background(), tx)
}
func (f *fakeRepository) CreateTransactionWithBudget(_ context.Context, tx domain.Transaction) (domain.Transaction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	budget, hasBudget := f.budgets[tx.UserID+":"+tx.Category]
	if hasBudget {
		var spent float64
		for _, existing := range f.expenses {
			if existing.UserID == tx.UserID && existing.Category == tx.Category {
				spent += existing.Amount
			}
		}
		if spent+tx.Amount > budget.Limit {
			return domain.Transaction{}, domain.ErrBudgetExceeded
		}
	}
	tx.ID = f.nextID
	f.nextID++
	f.expenses = append(f.expenses, tx)
	return tx, nil
}
func (f *fakeRepository) ListTransactions(_ context.Context, userID string) ([]domain.Transaction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	items := make([]domain.Transaction, 0)
	for _, tx := range f.expenses {
		if tx.UserID == userID {
			items = append(items, tx)
		}
	}
	return items, nil
}
func (f *fakeRepository) SumByCategory(_ context.Context, userID, category string) (float64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var total float64
	for _, tx := range f.expenses {
		if tx.UserID == userID && tx.Category == category {
			total += tx.Amount
		}
	}
	return total, nil
}
func (f *fakeRepository) ListExpenseCategories(_ context.Context, userID, from, to string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	seen := make(map[string]bool)
	categories := make([]string, 0)
	for _, tx := range f.expenses {
		if tx.UserID == userID && tx.Date >= from && tx.Date <= to && !seen[tx.Category] {
			seen[tx.Category] = true
			categories = append(categories, tx.Category)
		}
	}
	return categories, nil
}
func (f *fakeRepository) SumExpensesByCategory(_ context.Context, userID, category, from, to string) (float64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var total float64
	for _, tx := range f.expenses {
		if tx.UserID == userID && tx.Category == category && tx.Date >= from && tx.Date <= to {
			total += tx.Amount
		}
	}
	return total, nil
}
func (f *fakeRepository) GetReportSummary(context.Context, string, string, string) (domain.ReportSummary, error) {
	return domain.ReportSummary{}, nil
}

func TestAddTransactionEnforcesBudget(t *testing.T) {
	ctx := domain.WithUserID(context.Background(), "user-1")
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
	ctx := domain.WithUserID(context.Background(), "user-1")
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

func TestBulkImportTransactionsCollectsPartialResults(t *testing.T) {
	repo := newFakeRepository()
	svc := New(repo, nil)
	ctx := domain.WithUserID(context.Background(), "user-1")

	// One valid item, one invalid amount, and one missing category.
	items := []domain.Transaction{
		{Amount: 25, Category: "food", Date: "2026-11-20"},
		{Amount: 0, Category: "food", Date: "2026-11-20"},
		{Amount: 10, Category: "", Date: "2026-11-20"},
	}
	result, err := svc.BulkImportTransactions(ctx, items, 2)
	if err != nil {
		t.Fatalf("BulkImportTransactions() error = %v", err)
	}
	if result.Accepted != 1 || result.Rejected != 2 {
		t.Fatalf("unexpected summary: %#v", result)
	}
	if len(result.Errors) != 2 {
		t.Fatalf("expected 2 indexed errors, got %#v", result.Errors)
	}
	if result.Errors[0].Index < 0 || result.Errors[1].Index < 0 {
		t.Fatalf("error indexes must be non-negative: %#v", result.Errors)
	}
}

func TestBulkImportTransactionsHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	svc := New(newFakeRepository(), nil)
	_, err := svc.BulkImportTransactions(ctx, []domain.Transaction{
		{Amount: 10, Category: "food"},
	}, 1)
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}

func TestBulkImportTransactionsEmptyInput(t *testing.T) {
	svc := New(newFakeRepository(), nil)
	result, err := svc.BulkImportTransactions(context.Background(), nil, 4)
	if err != nil {
		t.Fatal(err)
	}
	if result.Accepted != 0 || result.Rejected != 0 || len(result.Errors) != 0 {
		t.Fatalf("expected empty summary, got %#v", result)
	}
}

type memoryReportCache struct {
	values map[string][]byte
	gets   int
	sets   int
	ttl    time.Duration
}

func (m *memoryReportCache) Get(_ context.Context, key string) ([]byte, error) {
	m.gets++
	value, ok := m.values[key]
	if !ok {
		return nil, errors.New("cache miss")
	}
	return value, nil
}
func (m *memoryReportCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	if m.values == nil {
		m.values = map[string][]byte{}
	}
	m.values[key] = append([]byte(nil), value...)
	m.sets++
	m.ttl = ttl
	return nil
}
func TestGetReportSummaryCachesResult(t *testing.T) {
	ctx := domain.WithUserID(context.Background(), "user-1")
	repo := newFakeRepository()
	cache := &memoryReportCache{}
	svc := New(repo, cache)
	_, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 15, Category: "food", Date: "2026-11-10"})
	if err != nil {
		t.Fatal(err)
	}
	first, err := svc.GetReportSummary(ctx, "2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.GetReportSummary(ctx, "2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	if first.Total != second.Total || second.Total != 15 {
		t.Fatalf("unexpected cached result: first=%v second=%v", first.Total, second.Total)
	}
	if cache.gets != 2 || cache.sets != 1 {
		t.Fatalf("expected 2 reads and 1 write, got gets=%d sets=%d", cache.gets, cache.sets)
	}
	if cache.ttl != 30*time.Second {
		t.Fatalf("expected 30 second TTL, got %s", cache.ttl)
	}
}

func TestBudgetsAndTransactionsAreIsolatedByUser(t *testing.T) {
	repo := newFakeRepository()
	svc := New(repo, nil)
	userA := domain.WithUserID(context.Background(), "user-a")
	userB := domain.WithUserID(context.Background(), "user-b")

	if err := svc.SetBudget(userA, domain.Budget{Category: "food", Limit: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddTransaction(userA, domain.Transaction{Amount: 20, Category: "food"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddTransaction(userB, domain.Transaction{Amount: 90, Category: "food"}); err != nil {
		t.Fatalf("another user's budget must not affect this user: %v", err)
	}
	itemsA, err := svc.ListTransactions(userA)
	if err != nil {
		t.Fatal(err)
	}
	itemsB, err := svc.ListTransactions(userB)
	if err != nil {
		t.Fatal(err)
	}
	if len(itemsA) != 1 || len(itemsB) != 1 {
		t.Fatalf("expected each user to see only their own transaction: A=%d B=%d", len(itemsA), len(itemsB))
	}
	budgetsB, err := svc.ListBudgets(userB)
	if err != nil {
		t.Fatal(err)
	}
	if len(budgetsB) != 0 {
		t.Fatalf("user B must not see user A's budget: %#v", budgetsB)
	}
}

func TestBusinessWritesRequireAuthenticatedUser(t *testing.T) {
	svc := New(newFakeRepository(), nil)
	ctx := context.Background()

	if _, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 10, Category: "food"}); err == nil {
		t.Fatal("expected transaction write without user identity to be rejected")
	}
	if err := svc.SetBudget(ctx, domain.Budget{Category: "food", Limit: 100}); err == nil {
		t.Fatal("expected budget write without user identity to be rejected")
	}
}

func TestConcurrentTransactionsCannotExceedBudget(t *testing.T) {
	repo := newFakeRepository()
	svc := New(repo, nil)
	ctx := domain.WithUserID(context.Background(), "user-concurrent")
	if err := svc.SetBudget(ctx, domain.Budget{Category: "food", Limit: 100}); err != nil {
		t.Fatal(err)
	}

	const requests = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	accepted := 0
	rejected := 0
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.AddTransaction(ctx, domain.Transaction{Amount: 10, Category: "food"})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				accepted++
			case errors.Is(err, domain.ErrBudgetExceeded):
				rejected++
			default:
				t.Errorf("unexpected transaction error: %v", err)
			}
		}()
	}
	wg.Wait()
	if accepted != 10 || rejected != 10 {
		t.Fatalf("expected 10 accepted and 10 rejected, got accepted=%d rejected=%d", accepted, rejected)
	}
}

func TestReportCacheIsScopedByUser(t *testing.T) {
	repo := newFakeRepository()
	cache := &memoryReportCache{}
	svc := New(repo, cache)
	userA := domain.WithUserID(context.Background(), "cache-user-a")
	userB := domain.WithUserID(context.Background(), "cache-user-b")

	if _, err := svc.AddTransaction(userA, domain.Transaction{Amount: 10, Category: "food", Date: "2026-11-10"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddTransaction(userB, domain.Transaction{Amount: 90, Category: "food", Date: "2026-11-10"}); err != nil {
		t.Fatal(err)
	}
	reportA, err := svc.GetReportSummary(userA, "2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	reportB, err := svc.GetReportSummary(userB, "2026-11-01", "2026-11-30")
	if err != nil {
		t.Fatal(err)
	}
	if reportA.Total != 10 || reportB.Total != 90 {
		t.Fatalf("report cache leaked across users: A=%v B=%v", reportA.Total, reportB.Total)
	}
	if cache.sets != 2 {
		t.Fatalf("expected separate cache entries per user, got %d", cache.sets)
	}
}
