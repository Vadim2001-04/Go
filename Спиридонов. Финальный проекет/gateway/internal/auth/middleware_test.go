package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"auth/token"
	"google.golang.org/grpc/metadata"
)

func TestMiddleware(t *testing.T) {
	secret := strings.Repeat("x", 40)
	raw, _, err := token.Issue("user-42", "user@example.com", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserID(r.Context()) != "user-42" {
			t.Fatalf("user id missing from context")
		}
		md, ok := metadata.FromOutgoingContext(r.Context())
		if !ok || len(md.Get("x-cashcraft-user-id")) != 1 || md.Get("x-cashcraft-user-id")[0] != "user-42" {
			t.Fatalf("user identity was not forwarded to gRPC metadata: %#v", md)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	handler := Middleware(secret, next)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
}
func TestMiddlewareRejectsMissingAndInvalidTokens(t *testing.T) {
	handler := Middleware(strings.Repeat("x", 40), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	for _, authorization := range []string{"", "Basic abc", "Bearer invalid"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", authorization)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("authorization %q: expected 401, got %d", authorization, rec.Code)
		}
	}
}
