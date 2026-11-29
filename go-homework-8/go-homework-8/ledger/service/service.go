package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

	key := fmt.Sprintf("report:summary:%s:%s", from, to)
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, key); err == nil {
			var report domain.ReportSummary
			if json.Unmarshal(cached, &report) == nil {
				return report, nil
			}
		}
	}

	report, err := s.repository.GetReportSummary(ctx, from, to)
	if err != nil {
		return domain.ReportSummary{}, err
	}
	if s.cache != nil {
		if encoded, err := json.Marshal(report); err == nil {
			// Cache failures must not make a successful report unavailable.
			_ = s.cache.Set(ctx, key, encoded, 30*time.Second)
		}
	}
	return report, nil
}
