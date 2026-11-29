package grpcserver

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"ledger/domain"
)

func TestUserContextInterceptor(t *testing.T) {
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(userIDMetadataKey, "user-123"))
	_, err := UserContextInterceptor(ctx, nil, &grpc.UnaryServerInfo{}, func(ctx context.Context, _ any) (any, error) {
		if got := domain.UserIDFromContext(ctx); got != "user-123" {
			t.Fatalf("expected user-123 in context, got %q", got)
		}
		return "ok", nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUserContextInterceptorRejectsAmbiguousIdentity(t *testing.T) {
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		userIDMetadataKey, "user-a",
		userIDMetadataKey, "user-b",
	))
	_, err := UserContextInterceptor(ctx, nil, &grpc.UnaryServerInfo{}, func(context.Context, any) (any, error) {
		t.Fatal("handler must not run for ambiguous identity")
		return nil, nil
	})
	if err == nil {
		t.Fatal("expected unauthenticated error")
	}
}
