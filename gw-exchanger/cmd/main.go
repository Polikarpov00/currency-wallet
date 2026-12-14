package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/Polikarpov00/gw-exchanger/internal/config"
	"github.com/Polikarpov00/gw-exchanger/internal/grpcserver"
	"github.com/Polikarpov00/gw-exchanger/internal/storages/postgres"
	"github.com/Polikarpov00/gw-exchanger/pkg/logger"
	"github.com/Polikarpov00/proto-exchange/exchange"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	if err := run(); err != nil {
		slog.Error("exchanger stopped with error", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	path := flag.String("c", "", "path to config file")
	flag.Parse()
	cfg, err := config.Load(*path)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	log := logger.New(cfg.LogLevel)
	slog.SetDefault(log)
	log.Debug("config loaded", slog.String("grpc_port", cfg.GRPCPort), slog.String("db_host", cfg.DB.Host))

	conn, err := postgres.New(ctx, cfg.DB.DSN())
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer conn.Close()

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		return fmt.Errorf("server listen: %w", err)
	}
	s := grpc.NewServer()
	exchange.RegisterExchangeServiceServer(s, grpcserver.New(conn, log))
	reflection.Register(s)

	errCh := make(chan error, 1)
	go func() {
		log.Info("grpc server started", slog.String("port", cfg.GRPCPort))
		errCh <- s.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		log.Info("shutting down")
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
	}

	s.GracefulStop()
	log.Info("server stopped")
	return nil
}
