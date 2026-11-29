package grpcserver

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"ledger/domain"
)

const userIDMetadataKey = "x-cashcraft-user-id"

// UserContextInterceptor transfers the authenticated Gateway identity from gRPC
// metadata into the request context consumed by Ledger's application layer.
// Empty identity is permitted for the internal readiness probe; business writes
// and report generation reject it in the service layer.
func UserContextInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get(userIDMetadataKey)
	if len(values) > 1 {
		return nil, status.Error(codes.Unauthenticated, "ambiguous user identity")
	}
	userID := ""
	if len(values) == 1 {
		userID = values[0]
		if userID == "" {
			return nil, status.Error(codes.Unauthenticated, "empty user identity")
		}
	}
	return handler(domain.WithUserID(ctx, userID), req)
}
