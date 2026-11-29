// Code in this file is generated from proto/ledger/v1/ledger.proto.
package ledgerv1

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
	empty "google.golang.org/protobuf/types/known/emptypb"
)

const _ = grpc.SupportPackageIsVersion7

type LedgerServiceClient interface {
	AddTransaction(ctx context.Context, in *CreateTransactionRequest, opts ...grpc.CallOption) (*Transaction, error)
	ListTransactions(ctx context.Context, in *empty.Empty, opts ...grpc.CallOption) (*ListTransactionsResponse, error)
	SetBudget(ctx context.Context, in *CreateBudgetRequest, opts ...grpc.CallOption) (*Budget, error)
	ListBudgets(ctx context.Context, in *empty.Empty, opts ...grpc.CallOption) (*ListBudgetsResponse, error)
	GetReportSummary(ctx context.Context, in *ReportSummaryRequest, opts ...grpc.CallOption) (*ReportSummaryResponse, error)
	BulkImportTransactions(ctx context.Context, in *BulkImportRequest, opts ...grpc.CallOption) (*BulkImportResponse, error)
}
type ledgerServiceClient struct{ cc grpc.ClientConnInterface }

func NewLedgerServiceClient(cc grpc.ClientConnInterface) LedgerServiceClient {
	return &ledgerServiceClient{cc}
}
func (c *ledgerServiceClient) AddTransaction(ctx context.Context, in *CreateTransactionRequest, opts ...grpc.CallOption) (*Transaction, error) {
	out := new(Transaction)
	err := c.cc.Invoke(ctx, "/ledger.v1.LedgerService/AddTransaction", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
func (c *ledgerServiceClient) ListTransactions(ctx context.Context, in *empty.Empty, opts ...grpc.CallOption) (*ListTransactionsResponse, error) {
	out := new(ListTransactionsResponse)
	err := c.cc.Invoke(ctx, "/ledger.v1.LedgerService/ListTransactions", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
func (c *ledgerServiceClient) SetBudget(ctx context.Context, in *CreateBudgetRequest, opts ...grpc.CallOption) (*Budget, error) {
	out := new(Budget)
	err := c.cc.Invoke(ctx, "/ledger.v1.LedgerService/SetBudget", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
func (c *ledgerServiceClient) ListBudgets(ctx context.Context, in *empty.Empty, opts ...grpc.CallOption) (*ListBudgetsResponse, error) {
	out := new(ListBudgetsResponse)
	err := c.cc.Invoke(ctx, "/ledger.v1.LedgerService/ListBudgets", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
func (c *ledgerServiceClient) GetReportSummary(ctx context.Context, in *ReportSummaryRequest, opts ...grpc.CallOption) (*ReportSummaryResponse, error) {
	out := new(ReportSummaryResponse)
	err := c.cc.Invoke(ctx, "/ledger.v1.LedgerService/GetReportSummary", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
func (c *ledgerServiceClient) BulkImportTransactions(ctx context.Context, in *BulkImportRequest, opts ...grpc.CallOption) (*BulkImportResponse, error) {
	out := new(BulkImportResponse)
	err := c.cc.Invoke(ctx, "/ledger.v1.LedgerService/BulkImportTransactions", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type LedgerServiceServer interface {
	AddTransaction(context.Context, *CreateTransactionRequest) (*Transaction, error)
	ListTransactions(context.Context, *empty.Empty) (*ListTransactionsResponse, error)
	SetBudget(context.Context, *CreateBudgetRequest) (*Budget, error)
	ListBudgets(context.Context, *empty.Empty) (*ListBudgetsResponse, error)
	GetReportSummary(context.Context, *ReportSummaryRequest) (*ReportSummaryResponse, error)
	BulkImportTransactions(context.Context, *BulkImportRequest) (*BulkImportResponse, error)
}
type UnimplementedLedgerServiceServer struct{}

func (UnimplementedLedgerServiceServer) AddTransaction(context.Context, *CreateTransactionRequest) (*Transaction, error) {
	return nil, status.Error(codes.Unimplemented, "method AddTransaction not implemented")
}
func (UnimplementedLedgerServiceServer) ListTransactions(context.Context, *empty.Empty) (*ListTransactionsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListTransactions not implemented")
}
func (UnimplementedLedgerServiceServer) SetBudget(context.Context, *CreateBudgetRequest) (*Budget, error) {
	return nil, status.Error(codes.Unimplemented, "method SetBudget not implemented")
}
func (UnimplementedLedgerServiceServer) ListBudgets(context.Context, *empty.Empty) (*ListBudgetsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListBudgets not implemented")
}
func (UnimplementedLedgerServiceServer) GetReportSummary(context.Context, *ReportSummaryRequest) (*ReportSummaryResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetReportSummary not implemented")
}
func (UnimplementedLedgerServiceServer) BulkImportTransactions(context.Context, *BulkImportRequest) (*BulkImportResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method BulkImportTransactions not implemented")
}

func RegisterLedgerServiceServer(s grpc.ServiceRegistrar, srv LedgerServiceServer) {
	s.RegisterService(&LedgerService_ServiceDesc, srv)
}
func unaryHandler[Req any](srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor, fullMethod string, newReq func() *Req, invoke func(context.Context, *Req) (any, error)) (any, error) {
	in := newReq()
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return invoke(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: fullMethod}
	handler := func(ctx context.Context, req any) (any, error) { return invoke(ctx, req.(*Req)) }
	return interceptor(ctx, in, info, handler)
}

var LedgerService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "ledger.v1.LedgerService",
	HandlerType: (*LedgerServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "AddTransaction", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
			return unaryHandler(srv, ctx, dec, i, "/ledger.v1.LedgerService/AddTransaction", func() *CreateTransactionRequest { return new(CreateTransactionRequest) }, func(c context.Context, r *CreateTransactionRequest) (any, error) {
				return srv.(LedgerServiceServer).AddTransaction(c, r)
			})
		}},
		{MethodName: "ListTransactions", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
			return unaryHandler(srv, ctx, dec, i, "/ledger.v1.LedgerService/ListTransactions", func() *empty.Empty { return new(empty.Empty) }, func(c context.Context, r *empty.Empty) (any, error) {
				return srv.(LedgerServiceServer).ListTransactions(c, r)
			})
		}},
		{MethodName: "SetBudget", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
			return unaryHandler(srv, ctx, dec, i, "/ledger.v1.LedgerService/SetBudget", func() *CreateBudgetRequest { return new(CreateBudgetRequest) }, func(c context.Context, r *CreateBudgetRequest) (any, error) {
				return srv.(LedgerServiceServer).SetBudget(c, r)
			})
		}},
		{MethodName: "ListBudgets", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
			return unaryHandler(srv, ctx, dec, i, "/ledger.v1.LedgerService/ListBudgets", func() *empty.Empty { return new(empty.Empty) }, func(c context.Context, r *empty.Empty) (any, error) {
				return srv.(LedgerServiceServer).ListBudgets(c, r)
			})
		}},
		{MethodName: "GetReportSummary", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
			return unaryHandler(srv, ctx, dec, i, "/ledger.v1.LedgerService/GetReportSummary", func() *ReportSummaryRequest { return new(ReportSummaryRequest) }, func(c context.Context, r *ReportSummaryRequest) (any, error) {
				return srv.(LedgerServiceServer).GetReportSummary(c, r)
			})
		}},
		{MethodName: "BulkImportTransactions", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
			return unaryHandler(srv, ctx, dec, i, "/ledger.v1.LedgerService/BulkImportTransactions", func() *BulkImportRequest { return new(BulkImportRequest) }, func(c context.Context, r *BulkImportRequest) (any, error) {
				return srv.(LedgerServiceServer).BulkImportTransactions(c, r)
			})
		}},
	},
	Streams: []grpc.StreamDesc{}, Metadata: "proto/ledger/v1/ledger.proto",
}
