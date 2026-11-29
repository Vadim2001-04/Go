package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"auth/token"
	"google.golang.org/grpc/metadata"
)

type contextKey string

const claimsKey contextKey = "cashcraft.jwt.claims"

func Middleware(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeUnauthorized(w)
			return
		}
		claims, err := token.Verify(parts[1], secret, time.Now())
		if err != nil {
			writeUnauthorized(w)
			return
		}
		ctx := context.WithValue(r.Context(), claimsKey, claims)
		ctx = metadata.AppendToOutgoingContext(ctx, "x-cashcraft-user-id", claims.Subject)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("WWW-Authenticate", `Bearer realm="cashcraft"`)
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"authentication required"}` + "\n"))
}
func UserID(ctx context.Context) string {
	claims, ok := ctx.Value(claimsKey).(token.Claims)
	if !ok {
		return ""
	}
	return claims.Subject
}
