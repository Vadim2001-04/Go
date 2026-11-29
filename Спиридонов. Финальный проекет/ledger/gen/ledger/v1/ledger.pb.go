// Code in this file is generated from proto/ledger/v1/ledger.proto.
// Source-compatible protobuf messages for the Ledger gRPC contract.
package ledgerv1

import (
	"bytes"
	"compress/gzip"
	"fmt"

	oldproto "github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/protoc-gen-go/descriptor"
)

var _ = oldproto.Marshal

type Transaction struct {
	Id          int64   `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Amount      float64 `protobuf:"fixed64,2,opt,name=amount,proto3" json:"amount,omitempty"`
	Category    string  `protobuf:"bytes,3,opt,name=category,proto3" json:"category,omitempty"`
	Description string  `protobuf:"bytes,4,opt,name=description,proto3" json:"description,omitempty"`
	Date        string  `protobuf:"bytes,5,opt,name=date,proto3" json:"date,omitempty"`
}
type Budget struct {
	Id       int64   `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Category string  `protobuf:"bytes,2,opt,name=category,proto3" json:"category,omitempty"`
	Limit    float64 `protobuf:"fixed64,3,opt,name=limit,proto3" json:"limit,omitempty"`
}
type CreateTransactionRequest struct {
	Amount      float64 `protobuf:"fixed64,1,opt,name=amount,proto3" json:"amount,omitempty"`
	Category    string  `protobuf:"bytes,2,opt,name=category,proto3" json:"category,omitempty"`
	Description string  `protobuf:"bytes,3,opt,name=description,proto3" json:"description,omitempty"`
	Date        string  `protobuf:"bytes,4,opt,name=date,proto3" json:"date,omitempty"`
}
type CreateBudgetRequest struct {
	Category string  `protobuf:"bytes,1,opt,name=category,proto3" json:"category,omitempty"`
	Limit    float64 `protobuf:"fixed64,2,opt,name=limit,proto3" json:"limit,omitempty"`
}
type ListTransactionsResponse struct {
	Transactions []*Transaction `protobuf:"bytes,1,rep,name=transactions,proto3" json:"transactions,omitempty"`
}
type ListBudgetsResponse struct {
	Budgets []*Budget `protobuf:"bytes,1,rep,name=budgets,proto3" json:"budgets,omitempty"`
}
type ReportSummaryRequest struct {
	From string `protobuf:"bytes,1,opt,name=from,proto3" json:"from,omitempty"`
	To   string `protobuf:"bytes,2,opt,name=to,proto3" json:"to,omitempty"`
}
type ReportSummaryResponse struct {
	Totals map[string]float64 `protobuf:"bytes,1,rep,name=totals,proto3" json:"totals,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"fixed64,2,opt,name=value,proto3"`
	Total  float64            `protobuf:"fixed64,2,opt,name=total,proto3" json:"total,omitempty"`
}
type BulkImportRequest struct {
	Transactions []*CreateTransactionRequest `protobuf:"bytes,1,rep,name=transactions,proto3" json:"transactions,omitempty"`
	Workers      int32                       `protobuf:"varint,2,opt,name=workers,proto3" json:"workers,omitempty"`
}
type ImportItemError struct {
	Index int32  `protobuf:"varint,1,opt,name=index,proto3" json:"index,omitempty"`
	Error string `protobuf:"bytes,2,opt,name=error,proto3" json:"error,omitempty"`
}
type BulkImportResponse struct {
	Accepted int32              `protobuf:"varint,1,opt,name=accepted,proto3" json:"accepted,omitempty"`
	Rejected int32              `protobuf:"varint,2,opt,name=rejected,proto3" json:"rejected,omitempty"`
	Errors   []*ImportItemError `protobuf:"bytes,3,rep,name=errors,proto3" json:"errors,omitempty"`
}

func (m *Transaction) Reset()              { *m = Transaction{} }
func (m *Budget) Reset()                   { *m = Budget{} }
func (m *CreateTransactionRequest) Reset() { *m = CreateTransactionRequest{} }
func (m *CreateBudgetRequest) Reset()      { *m = CreateBudgetRequest{} }
func (m *ListTransactionsResponse) Reset() { *m = ListTransactionsResponse{} }
func (m *ListBudgetsResponse) Reset()      { *m = ListBudgetsResponse{} }
func (m *ReportSummaryRequest) Reset()     { *m = ReportSummaryRequest{} }
func (m *ReportSummaryResponse) Reset()    { *m = ReportSummaryResponse{} }
func (m *BulkImportRequest) Reset()        { *m = BulkImportRequest{} }
func (m *ImportItemError) Reset()          { *m = ImportItemError{} }
func (m *BulkImportResponse) Reset()       { *m = BulkImportResponse{} }

func (m *Transaction) String() string              { return oldproto.CompactTextString(m) }
func (m *Budget) String() string                   { return oldproto.CompactTextString(m) }
func (m *CreateTransactionRequest) String() string { return oldproto.CompactTextString(m) }
func (m *CreateBudgetRequest) String() string      { return oldproto.CompactTextString(m) }
func (m *ListTransactionsResponse) String() string { return oldproto.CompactTextString(m) }
func (m *ListBudgetsResponse) String() string      { return oldproto.CompactTextString(m) }
func (m *ReportSummaryRequest) String() string     { return oldproto.CompactTextString(m) }
func (m *ReportSummaryResponse) String() string    { return oldproto.CompactTextString(m) }
func (m *BulkImportRequest) String() string        { return oldproto.CompactTextString(m) }
func (m *ImportItemError) String() string          { return oldproto.CompactTextString(m) }
func (m *BulkImportResponse) String() string       { return oldproto.CompactTextString(m) }

func (*Transaction) ProtoMessage()              {}
func (*Budget) ProtoMessage()                   {}
func (*CreateTransactionRequest) ProtoMessage() {}
func (*CreateBudgetRequest) ProtoMessage()      {}
func (*ListTransactionsResponse) ProtoMessage() {}
func (*ListBudgetsResponse) ProtoMessage()      {}
func (*ReportSummaryRequest) ProtoMessage()     {}
func (*ReportSummaryResponse) ProtoMessage()    {}
func (*BulkImportRequest) ProtoMessage()        {}
func (*ImportItemError) ProtoMessage()          {}
func (*BulkImportResponse) ProtoMessage()       {}

var fileDescriptor = buildFileDescriptor()

func (m *Transaction) Descriptor() ([]byte, []int)              { return fileDescriptor, []int{0} }
func (m *Budget) Descriptor() ([]byte, []int)                   { return fileDescriptor, []int{1} }
func (m *CreateTransactionRequest) Descriptor() ([]byte, []int) { return fileDescriptor, []int{2} }
func (m *CreateBudgetRequest) Descriptor() ([]byte, []int)      { return fileDescriptor, []int{3} }
func (m *ListTransactionsResponse) Descriptor() ([]byte, []int) { return fileDescriptor, []int{4} }
func (m *ListBudgetsResponse) Descriptor() ([]byte, []int)      { return fileDescriptor, []int{5} }
func (m *ReportSummaryRequest) Descriptor() ([]byte, []int)     { return fileDescriptor, []int{6} }
func (m *ReportSummaryResponse) Descriptor() ([]byte, []int)    { return fileDescriptor, []int{7} }
func (m *BulkImportRequest) Descriptor() ([]byte, []int)        { return fileDescriptor, []int{8} }
func (m *ImportItemError) Descriptor() ([]byte, []int)          { return fileDescriptor, []int{9} }
func (m *BulkImportResponse) Descriptor() ([]byte, []int)       { return fileDescriptor, []int{10} }

func (m *Transaction) GetId() int64 {
	if m != nil {
		return m.Id
	}
	return 0
}
func (m *Transaction) GetAmount() float64 {
	if m != nil {
		return m.Amount
	}
	return 0
}
func (m *Transaction) GetCategory() string {
	if m != nil {
		return m.Category
	}
	return ""
}
func (m *Transaction) GetDescription() string {
	if m != nil {
		return m.Description
	}
	return ""
}
func (m *Transaction) GetDate() string {
	if m != nil {
		return m.Date
	}
	return ""
}
func (m *Budget) GetId() int64 {
	if m != nil {
		return m.Id
	}
	return 0
}
func (m *Budget) GetCategory() string {
	if m != nil {
		return m.Category
	}
	return ""
}
func (m *Budget) GetLimit() float64 {
	if m != nil {
		return m.Limit
	}
	return 0
}
func (m *CreateTransactionRequest) GetAmount() float64 {
	if m != nil {
		return m.Amount
	}
	return 0
}
func (m *CreateTransactionRequest) GetCategory() string {
	if m != nil {
		return m.Category
	}
	return ""
}
func (m *CreateTransactionRequest) GetDescription() string {
	if m != nil {
		return m.Description
	}
	return ""
}
func (m *CreateTransactionRequest) GetDate() string {
	if m != nil {
		return m.Date
	}
	return ""
}
func (m *CreateBudgetRequest) GetCategory() string {
	if m != nil {
		return m.Category
	}
	return ""
}
func (m *CreateBudgetRequest) GetLimit() float64 {
	if m != nil {
		return m.Limit
	}
	return 0
}
func (m *ListTransactionsResponse) GetTransactions() []*Transaction {
	if m != nil {
		return m.Transactions
	}
	return nil
}
func (m *ListBudgetsResponse) GetBudgets() []*Budget {
	if m != nil {
		return m.Budgets
	}
	return nil
}
func (m *ReportSummaryRequest) GetFrom() string {
	if m != nil {
		return m.From
	}
	return ""
}
func (m *ReportSummaryRequest) GetTo() string {
	if m != nil {
		return m.To
	}
	return ""
}
func (m *ReportSummaryResponse) GetTotals() map[string]float64 {
	if m != nil {
		return m.Totals
	}
	return nil
}
func (m *ReportSummaryResponse) GetTotal() float64 {
	if m != nil {
		return m.Total
	}
	return 0
}
func (m *BulkImportRequest) GetTransactions() []*CreateTransactionRequest {
	if m != nil {
		return m.Transactions
	}
	return nil
}
func (m *BulkImportRequest) GetWorkers() int32 {
	if m != nil {
		return m.Workers
	}
	return 0
}
func (m *ImportItemError) GetIndex() int32 {
	if m != nil {
		return m.Index
	}
	return 0
}
func (m *ImportItemError) GetError() string {
	if m != nil {
		return m.Error
	}
	return ""
}
func (m *BulkImportResponse) GetAccepted() int32 {
	if m != nil {
		return m.Accepted
	}
	return 0
}
func (m *BulkImportResponse) GetRejected() int32 {
	if m != nil {
		return m.Rejected
	}
	return 0
}
func (m *BulkImportResponse) GetErrors() []*ImportItemError {
	if m != nil {
		return m.Errors
	}
	return nil
}

func field(name string, number int32, typ descriptor.FieldDescriptorProto_Type, label descriptor.FieldDescriptorProto_Label, typeName string) *descriptor.FieldDescriptorProto {
	f := &descriptor.FieldDescriptorProto{Name: oldproto.String(name), Number: oldproto.Int32(number), Type: typ.Enum(), Label: label.Enum()}
	if typeName != "" {
		f.TypeName = oldproto.String(typeName)
	}
	return f
}
func msg(name string, fields ...*descriptor.FieldDescriptorProto) *descriptor.DescriptorProto {
	return &descriptor.DescriptorProto{Name: oldproto.String(name), Field: fields}
}
func buildFileDescriptor() []byte {
	pkg := "ledger.v1"
	syntax := "proto3"
	mapEntry := &descriptor.DescriptorProto{
		Name: oldproto.String("TotalsEntry"),
		Field: []*descriptor.FieldDescriptorProto{
			field("key", 1, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
			field("value", 2, descriptor.FieldDescriptorProto_TYPE_DOUBLE, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
		},
		Options: &descriptor.MessageOptions{MapEntry: oldproto.Bool(true)},
	}
	reportResp := msg("ReportSummaryResponse",
		field("totals", 1, descriptor.FieldDescriptorProto_TYPE_MESSAGE, descriptor.FieldDescriptorProto_LABEL_REPEATED, ".ledger.v1.ReportSummaryResponse.TotalsEntry"),
		field("total", 2, descriptor.FieldDescriptorProto_TYPE_DOUBLE, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
	)
	reportResp.NestedType = []*descriptor.DescriptorProto{mapEntry}
	fd := &descriptor.FileDescriptorProto{
		Name:    oldproto.String("proto/ledger/v1/ledger.proto"),
		Package: &pkg, Syntax: &syntax,
		Dependency: []string{"google/protobuf/empty.proto"},
		MessageType: []*descriptor.DescriptorProto{
			msg("Transaction",
				field("id", 1, descriptor.FieldDescriptorProto_TYPE_INT64, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("amount", 2, descriptor.FieldDescriptorProto_TYPE_DOUBLE, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("category", 3, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("description", 4, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("date", 5, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, "")),
			msg("Budget",
				field("id", 1, descriptor.FieldDescriptorProto_TYPE_INT64, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("category", 2, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("limit", 3, descriptor.FieldDescriptorProto_TYPE_DOUBLE, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, "")),
			msg("CreateTransactionRequest",
				field("amount", 1, descriptor.FieldDescriptorProto_TYPE_DOUBLE, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("category", 2, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("description", 3, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("date", 4, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, "")),
			msg("CreateBudgetRequest",
				field("category", 1, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("limit", 2, descriptor.FieldDescriptorProto_TYPE_DOUBLE, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, "")),
			msg("ListTransactionsResponse", field("transactions", 1, descriptor.FieldDescriptorProto_TYPE_MESSAGE, descriptor.FieldDescriptorProto_LABEL_REPEATED, ".ledger.v1.Transaction")),
			msg("ListBudgetsResponse", field("budgets", 1, descriptor.FieldDescriptorProto_TYPE_MESSAGE, descriptor.FieldDescriptorProto_LABEL_REPEATED, ".ledger.v1.Budget")),
			msg("ReportSummaryRequest",
				field("from", 1, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("to", 2, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, "")),
			reportResp,
			msg("BulkImportRequest",
				field("transactions", 1, descriptor.FieldDescriptorProto_TYPE_MESSAGE, descriptor.FieldDescriptorProto_LABEL_REPEATED, ".ledger.v1.CreateTransactionRequest"),
				field("workers", 2, descriptor.FieldDescriptorProto_TYPE_INT32, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, "")),
			msg("ImportItemError",
				field("index", 1, descriptor.FieldDescriptorProto_TYPE_INT32, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("error", 2, descriptor.FieldDescriptorProto_TYPE_STRING, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, "")),
			msg("BulkImportResponse",
				field("accepted", 1, descriptor.FieldDescriptorProto_TYPE_INT32, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("rejected", 2, descriptor.FieldDescriptorProto_TYPE_INT32, descriptor.FieldDescriptorProto_LABEL_OPTIONAL, ""),
				field("errors", 3, descriptor.FieldDescriptorProto_TYPE_MESSAGE, descriptor.FieldDescriptorProto_LABEL_REPEATED, ".ledger.v1.ImportItemError")),
		},
	}
	raw, err := oldproto.Marshal(fd)
	if err != nil {
		panic(fmt.Sprintf("marshal proto descriptor: %v", err))
	}
	var compressed bytes.Buffer
	zipper := gzip.NewWriter(&compressed)
	if _, err := zipper.Write(raw); err != nil {
		panic(fmt.Sprintf("compress proto descriptor: %v", err))
	}
	if err := zipper.Close(); err != nil {
		panic(fmt.Sprintf("close proto descriptor: %v", err))
	}
	raw = compressed.Bytes()
	oldproto.RegisterFile("proto/ledger/v1/ledger.proto", raw)
	oldproto.RegisterType((*Transaction)(nil), "ledger.v1.Transaction")
	oldproto.RegisterType((*Budget)(nil), "ledger.v1.Budget")
	oldproto.RegisterType((*CreateTransactionRequest)(nil), "ledger.v1.CreateTransactionRequest")
	oldproto.RegisterType((*CreateBudgetRequest)(nil), "ledger.v1.CreateBudgetRequest")
	oldproto.RegisterType((*ListTransactionsResponse)(nil), "ledger.v1.ListTransactionsResponse")
	oldproto.RegisterType((*ListBudgetsResponse)(nil), "ledger.v1.ListBudgetsResponse")
	oldproto.RegisterType((*ReportSummaryRequest)(nil), "ledger.v1.ReportSummaryRequest")
	oldproto.RegisterType((*ReportSummaryResponse)(nil), "ledger.v1.ReportSummaryResponse")
	oldproto.RegisterType((*BulkImportRequest)(nil), "ledger.v1.BulkImportRequest")
	oldproto.RegisterType((*ImportItemError)(nil), "ledger.v1.ImportItemError")
	oldproto.RegisterType((*BulkImportResponse)(nil), "ledger.v1.BulkImportResponse")
	return raw
}
