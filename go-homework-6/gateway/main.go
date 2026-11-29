package main

import (
	"log"
	"net/http"

	"gateway/internal/api"
)

func main() {
	mux := http.NewServeMux()
	handler := api.NewHandler()
	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:    ":8080",
		Handler: api.LoggingMiddleware(mux),
	}

	log.Println("Gateway API started on port 8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Gateway server error: %v", err)
	}
}
