package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ledger/app"
	ledgerv1 "ledger/gen/ledger/v1"
	"ledger/transport/grpcserver"

	"google.golang.org/grpc"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	appService, closeFn, err := app.New(ctx, app.ConfigFromEnv())
	if err != nil {
		log.Fatalf("initialize Ledger: %v", err)
	}
	defer func() {
		if err := closeFn(); err != nil {
			log.Printf("close Ledger resources: %v", err)
		}
	}()

	port := os.Getenv("LEDGER_PORT")
	if port == "" {
		port = "50051"
	}
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen gRPC: %v", err)
	}

	server := grpc.NewServer(grpc.UnaryInterceptor(grpcserver.UserContextInterceptor))
	ledgerv1.RegisterLedgerServiceServer(server, grpcserver.New(appService))
	serveErr := make(chan error, 1)
	go func() { log.Printf("Ledger gRPC server listening on :%s", port); serveErr <- server.Serve(listener) }()

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serveErr:
		if err != nil {
			log.Fatalf("serve Ledger gRPC: %v", err)
		}
	case <-signalCtx.Done():
		stopped := make(chan struct{})
		go func() { server.GracefulStop(); close(stopped) }()
		select {
		case <-stopped:
		case <-time.After(5 * time.Second):
			server.Stop()
		}
	}
}
