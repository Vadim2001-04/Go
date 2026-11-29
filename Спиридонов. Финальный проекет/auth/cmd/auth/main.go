package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"

	authv1 "auth/gen/auth/v1"
	"auth/internal/grpcserver"
	"auth/internal/repository/postgres"
	"auth/internal/service"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 characters")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := db.PingContext(ctx); err != nil {
		cancel()
		log.Fatalf("ping database: %v", err)
	}
	cancel()

	port := os.Getenv("AUTH_PORT")
	if port == "" {
		port = "50052"
	}
	ttl := time.Hour
	if raw := os.Getenv("JWT_TTL"); raw != "" {
		parsed, parseErr := time.ParseDuration(raw)
		if parseErr != nil || parsed <= 0 {
			log.Fatalf("invalid JWT_TTL %q: expected a positive Go duration", raw)
		}
		ttl = parsed
	}
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	server := grpc.NewServer()
	app := service.New(postgres.NewUsers(db), secret, ttl)
	authv1.RegisterAuthServiceServer(server, grpcserver.New(app))
	errCh := make(chan error, 1)
	go func() { log.Printf("Auth gRPC server listening on :%s", port); errCh <- server.Serve(listener) }()

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("Auth server: %v", err)
		}
	case <-signalCtx.Done():
		done := make(chan struct{})
		go func() { server.GracefulStop(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			server.Stop()
		}
	}
}
