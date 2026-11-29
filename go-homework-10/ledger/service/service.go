package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"ledger/domain"
)

type ReportCache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

type Service interface {
	SetBudget(ctx context.Context, budget domain.Budget) error
	GetBudget(ctx context.Context, category string) (domain.Budget, error)
	ListBudgets(ctx context.Context) ([]domain.Budget, error)
	AddTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error)
	ListTransactions(ctx context.Context) ([]domain.Transaction, error)
	GetReportSummary(ctx context.Context, from, to string) (domain.ReportSummary, error)
	BulkImportTransactions(ctx context.Context, transactions []domain.Transaction, workers int) (domain.BulkImportResult, error)
}

type service struct {
	repository domain.Repository
	cache      ReportCache
}

func New(repository domain.Repository, cache ReportCache) Service {
	return &service{repository: repository, cache: cache}
}

func (s *service) SetBudget(ctx context.Context, budget domain.Budget) error {
	if err := budget.Validate(); err != nil {
		return err
	}
	return s.repository.UpsertBudget(ctx, budget)
}

func (s *service) GetBudget(ctx context.Context, category string) (domain.Budget, error) {
	if category == "" {
		return domain.Budget{}, errors.New("budget category cannot be empty")
	}
	return s.repository.GetBudgetByCategory(ctx, category)
}

func (s *service) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	return s.repository.ListBudgets(ctx)
}

func (s *service) AddTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	if err := tx.Validate(); err != nil {
		return domain.Transaction{}, err
	}
	if tx.Date == "" {
		tx.Date = time.Now().Format("2006-01-02")
	}

	budget, err := s.repository.GetBudgetByCategory(ctx, tx.Category)
	if err != nil && !errors.Is(err, domain.ErrBudgetNotFound) {
		return domain.Transaction{}, fmt.Errorf("get category budget: %w", err)
	}
	if err == nil {
		spent, err := s.repository.SumByCategory(ctx, tx.Category)
		if err != nil {
			return domain.Transaction{}, err
		}
		if spent+tx.Amount > budget.Limit {
			return domain.Transaction{}, domain.ErrBudgetExceeded
		}
	}

	return s.repository.CreateTransaction(ctx, tx)
}

func (s *service) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	return s.repository.ListTransactions(ctx)
}

func (s *service) GetReportSummary(ctx context.Context, from, to string) (domain.ReportSummary, error) {
	if _, err := time.Parse("2006-01-02", from); err != nil {
		return domain.ReportSummary{}, errors.New("from must use YYYY-MM-DD format")
	}
	if _, err := time.Parse("2006-01-02", to); err != nil {
		return domain.ReportSummary{}, errors.New("to must use YYYY-MM-DD format")
	}
	if from > to {
		return domain.ReportSummary{}, errors.New("from date must not be after to date")
	}
	if err := ctx.Err(); err != nil {
		return domain.ReportSummary{}, err
	}

	key := fmt.Sprintf("report:summary:%s:%s", from, to)
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, key); err == nil {
			var report domain.ReportSummary
			if json.Unmarshal(cached, &report) == nil {
				return report, nil
			}
		}
	}

	categories, err := s.repository.ListExpenseCategories(ctx, from, to)
	if err != nil {
		return domain.ReportSummary{}, err
	}

	type categoryResult struct {
		category string
		total    float64
		err      error
	}
	results := make(chan categoryResult, len(categories))

	var wg sync.WaitGroup
	for _, category := range categories {
		category := category
		wg.Add(1)
		go func() {
			defer wg.Done()

			// Every repository call receives the request context, so a timeout
			// or client cancellation can interrupt the SQL operation.
			total, err := s.repository.SumExpensesByCategory(ctx, category, from, to)
			select {
			case results <- categoryResult{category: category, total: total, err: err}:
			case <-ctx.Done():
			}
		}()
	}

	// Heartbeat is deliberately independent of the calculation workers.
	heartbeatDone := make(chan struct{})
	heartbeatStop := make(chan struct{})
	go func() {
		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()
		defer close(heartbeatDone)

		for {
			select {
			case <-ticker.C:
				log.Printf("report summary calculation is running (%d categories)", len(categories))
			case <-ctx.Done():
				return
			case <-heartbeatStop:
				return
			}
		}
	}()

	workersDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(results)
		close(workersDone)
	}()

	report := domain.ReportSummary{
		From:       from,
		To:         to,
		ByCategory: make(map[string]float64, len(categories)),
	}

	var firstErr error
	for result := range results {
		if result.err != nil {
			if firstErr == nil {
				firstErr = result.err
			}
			continue
		}
		report.ByCategory[result.category] = result.total
		report.Total += result.total
	}

	<-workersDone
	close(heartbeatStop)
	<-heartbeatDone

	if err := ctx.Err(); err != nil {
		return domain.ReportSummary{}, err
	}
	if firstErr != nil {
		return domain.ReportSummary{}, firstErr
	}

	if s.cache != nil {
		if encoded, err := json.Marshal(report); err == nil {
			// Cache failures must not make a successful report unavailable.
			_ = s.cache.Set(ctx, key, encoded, 30*time.Second)
		}
	}
	return report, nil
}

type importJob struct {
	index       int
	transaction domain.Transaction
}

type importResult struct {
	index int
	err   error
}

// BulkImportTransactions imports transactions using a fixed-size worker pool.
// A single collector owns the summary, so counters and the error slice need no mutex.
func (s *service) BulkImportTransactions(
	ctx context.Context,
	transactions []domain.Transaction,
	workers int,
) (domain.BulkImportResult, error) {
	summary := domain.BulkImportResult{
		Errors: make([]domain.ImportItemError, 0),
	}
	if len(transactions) == 0 {
		return summary, nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(transactions) {
		workers = len(transactions)
	}
	if err := ctx.Err(); err != nil {
		return summary, err
	}

	jobs := make(chan importJob)
	results := make(chan importResult, len(transactions))

	var workerGroup sync.WaitGroup
	workerGroup.Add(workers)

	for workerID := 0; workerID < workers; workerID++ {
		go func() {
			defer workerGroup.Done()
			for job := range jobs {
				// Once cancelled, drain queued jobs as rejected results rather
				// than leaving the collector waiting for missing result entries.
				if err := ctx.Err(); err != nil {
					results <- importResult{index: job.index, err: err}
					continue
				}

				_, err := s.AddTransaction(ctx, job.transaction)
				results <- importResult{index: job.index, err: err}
			}
		}()
	}

	// The producer closes jobs after all input items have been dispatched.
	for index, transaction := range transactions {
		jobs <- importJob{index: index, transaction: transaction}
	}
	close(jobs)

	// The closer waits for every worker before closing results.
	go func() {
		workerGroup.Wait()
		close(results)
	}()

	// Only this collector mutates summary fields: no counter or slice data race.
	for result := range results {
		if result.err != nil {
			summary.Rejected++
			summary.Errors = append(summary.Errors, domain.ImportItemError{
				Index: result.index,
				Error: result.err.Error(),
			})
			continue
		}
		summary.Accepted++
	}

	if err := ctx.Err(); err != nil {
		return summary, err
	}
	return summary, nil
}
