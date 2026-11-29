package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"gateway/internal/api"
	"ledger/app"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	appService, closeFn, err := app.New(ctx, app.ConfigFromEnv())
	if err != nil {
		log.Fatalf("initialize application: %v", err)
	}
	defer func() {
		if err := closeFn(); err != nil {
			log.Printf("close application resources: %v", err)
		}
	}()

	mux := http.NewServeMux()
	api.NewHandler(appService).RegisterRoutes(mux)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           api.LoggingMiddleware(api.TimeoutMiddleware(2 * time.Second)(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Gateway API started on port 8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Gateway server error: %v", err)
	}
}
