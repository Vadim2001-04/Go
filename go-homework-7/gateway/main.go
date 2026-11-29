package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"gateway/internal/api"
	"ledger"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB, _ := strconv.Atoi(envOrDefault("REDIS_DB", "0"))

	if err := ledger.Init(ctx, os.Getenv("DATABASE_URL"), redisAddr, redisPassword, redisDB); err != nil {
		log.Fatalf("Ledger dependency initialization failed: %v", err)
	}
	defer func() {
		if err := ledger.Close(); err != nil {
			log.Printf("Error closing Ledger dependencies: %v", err)
		}
	}()

	mux := http.NewServeMux()
	api.NewHandler().RegisterRoutes(mux)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           api.LoggingMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Gateway API started on port 8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Gateway server error: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
