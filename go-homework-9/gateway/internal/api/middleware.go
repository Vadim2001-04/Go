package api

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"time"
)

// LoggingMiddleware logs the HTTP method, path, and request duration.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

type bufferedResponse struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func newBufferedResponse() *bufferedResponse {
	return &bufferedResponse{header: make(http.Header), status: http.StatusOK}
}

func (b *bufferedResponse) Header() http.Header {
	return b.header
}

func (b *bufferedResponse) WriteHeader(status int) {
	if b.status != http.StatusOK || b.body.Len() > 0 {
		return
	}
	b.status = status
}

func (b *bufferedResponse) Write(data []byte) (int, error) {
	return b.body.Write(data)
}

func (b *bufferedResponse) flushTo(w http.ResponseWriter) {
	for key, values := range b.header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(b.status)
	_, _ = w.Write(b.body.Bytes())
}

// TimeoutMiddleware gives each request a deadline. Handlers and repositories
// must observe r.Context() for cancellation to stop work promptly.
func TimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			recorder := newBufferedResponse()
			next.ServeHTTP(recorder, r.WithContext(ctx))

			if errors := ctx.Err(); errors != nil {
				writeError(w, http.StatusGatewayTimeout, "request timeout")
				return
			}
			recorder.flushTo(w)
		})
	}
}
