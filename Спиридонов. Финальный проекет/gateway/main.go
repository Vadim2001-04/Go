package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	authv1 "auth/gen/auth/v1"
	"gateway/internal/api"
	ledgerv1 "ledger/gen/ledger/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 characters")
	}
	startupCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	ledgerAddress := envOrDefault("LEDGER_ADDR", "localhost:50051")
	authAddress := envOrDefault("AUTH_ADDR", "localhost:50052")
	ledgerConn, err := grpc.DialContext(startupCtx, ledgerAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("connect to Ledger at %s: %v", ledgerAddress, err)
	}
	defer ledgerConn.Close()
	authConn, err := grpc.DialContext(startupCtx, authAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("connect to Auth at %s: %v", authAddress, err)
	}
	defer authConn.Close()

	mux := http.NewServeMux()
	api.NewHandler(ledgerv1.NewLedgerServiceClient(ledgerConn), authv1.NewAuthServiceClient(authConn), jwtSecret).RegisterRoutes(mux)
	server := &http.Server{
		Addr:              envOrDefault("GATEWAY_ADDR", ":8080"),
		Handler:           api.LoggingMiddleware(api.TimeoutMiddleware(3 * time.Second)(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() { log.Printf("Gateway HTTP API listening on %s", server.Addr); errCh <- server.ListenAndServe() }()
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Gateway server: %v", err)
		}
	case <-signalCtx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Gateway shutdown: %v", err)
		}
	}
}
func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
