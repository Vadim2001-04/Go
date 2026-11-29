package grpcserver

import (
	"context"
	"errors"

	"ledger/domain"
	ledgerv1 "ledger/gen/ledger/v1"
	"ledger/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	ledgerv1.UnimplementedLedgerServiceServer
	service service.Service
}

func New(app service.Service) *Server { return &Server{service: app} }

func toProtoTransaction(tx domain.Transaction) *ledgerv1.Transaction {
	return &ledgerv1.Transaction{Id: int64(tx.ID), Amount: tx.Amount, Category: tx.Category, Description: tx.Description, Date: tx.Date}
}
func toProtoBudget(b domain.Budget) *ledgerv1.Budget {
	return &ledgerv1.Budget{Id: int64(b.ID), Category: b.Category, Limit: b.Limit}
}
func toDomainTransaction(tx *ledgerv1.CreateTransactionRequest) domain.Transaction {
	return domain.Transaction{Amount: tx.GetAmount(), Category: tx.GetCategory(), Description: tx.GetDescription(), Date: tx.GetDate()}
}
func mapError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrBudgetExceeded):
		return status.Error(codes.FailedPrecondition, "budget exceeded")
	case errors.Is(err, domain.ErrBudgetNotFound):
		return status.Error(codes.InvalidArgument, "budget not found")
	case errors.Is(err, domain.ErrUserRequired):
		return status.Error(codes.Unauthenticated, "authenticated user is required")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request cancelled")
	case isValidationError(err):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, "internal ledger error")
	}
}
func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	switch err.Error() {
	case "transaction amount must be greater than zero",
		"transaction category cannot be empty",
		"transaction date must use YYYY-MM-DD format",
		"budget category cannot be empty",
		"budget limit must be greater than zero",
		"from must use YYYY-MM-DD format",
		"to must use YYYY-MM-DD format",
		"from date must not be after to date":
		return true
	default:
		return false
	}
}

func (s *Server) AddTransaction(ctx context.Context, req *ledgerv1.CreateTransactionRequest) (*ledgerv1.Transaction, error) {
	tx, err := s.service.AddTransaction(ctx, toDomainTransaction(req))
	if err != nil {
		return nil, mapError(err)
	}
	return toProtoTransaction(tx), nil
}
func (s *Server) ListTransactions(ctx context.Context, _ *emptypb.Empty) (*ledgerv1.ListTransactionsResponse, error) {
	items, err := s.service.ListTransactions(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	out := &ledgerv1.ListTransactionsResponse{Transactions: make([]*ledgerv1.Transaction, 0, len(items))}
	for _, item := range items {
		out.Transactions = append(out.Transactions, toProtoTransaction(item))
	}
	return out, nil
}
func (s *Server) SetBudget(ctx context.Context, req *ledgerv1.CreateBudgetRequest) (*ledgerv1.Budget, error) {
	b := domain.Budget{Category: req.GetCategory(), Limit: req.GetLimit()}
	if err := s.service.SetBudget(ctx, b); err != nil {
		return nil, mapError(err)
	}
	return toProtoBudget(b), nil
}
func (s *Server) ListBudgets(ctx context.Context, _ *emptypb.Empty) (*ledgerv1.ListBudgetsResponse, error) {
	items, err := s.service.ListBudgets(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	out := &ledgerv1.ListBudgetsResponse{Budgets: make([]*ledgerv1.Budget, 0, len(items))}
	for _, item := range items {
		out.Budgets = append(out.Budgets, toProtoBudget(item))
	}
	return out, nil
}
func (s *Server) GetReportSummary(ctx context.Context, req *ledgerv1.ReportSummaryRequest) (*ledgerv1.ReportSummaryResponse, error) {
	report, err := s.service.GetReportSummary(ctx, req.GetFrom(), req.GetTo())
	if err != nil {
		return nil, mapError(err)
	}
	return &ledgerv1.ReportSummaryResponse{Totals: report.ByCategory, Total: report.Total}, nil
}
func (s *Server) BulkImportTransactions(ctx context.Context, req *ledgerv1.BulkImportRequest) (*ledgerv1.BulkImportResponse, error) {
	items := make([]domain.Transaction, 0, len(req.GetTransactions()))
	for _, tx := range req.GetTransactions() {
		items = append(items, toDomainTransaction(tx))
	}
	result, err := s.service.BulkImportTransactions(ctx, items, int(req.GetWorkers()))
	if err != nil {
		return nil, mapError(err)
	}
	out := &ledgerv1.BulkImportResponse{Accepted: int32(result.Accepted), Rejected: int32(result.Rejected), Errors: make([]*ledgerv1.ImportItemError, 0, len(result.Errors))}
	for _, item := range result.Errors {
		out.Errors = append(out.Errors, &ledgerv1.ImportItemError{Index: int32(item.Index), Error: item.Error})
	}
	return out, nil
}
