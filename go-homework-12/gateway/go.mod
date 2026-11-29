module gateway

go 1.23

require (
	ledger v0.0.0
	google.golang.org/grpc v1.69.2
	google.golang.org/protobuf v1.35.2
)

replace ledger => ../ledger
