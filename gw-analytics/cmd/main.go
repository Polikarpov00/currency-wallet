package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Polikarpov00/gw-analytics/internal/config"
	"github.com/Polikarpov00/gw-analytics/internal/consumer"
	"github.com/Polikarpov00/gw-analytics/internal/handler"
	"github.com/Polikarpov00/gw-analytics/internal/storages/clickhouse"
	"github.com/Polikarpov00/gw-analytics/pkg/logger"
)

const shutdownTimeout = 5 * time.Second

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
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
	log.Info("config loaded",
		slog.String("http_port", cfg.HTTPPort),
		slog.Any("kafka_brokers", cfg.Kafka.Brokers),
		slog.String("topic", cfg.Kafka.Topic),
		slog.String("group_id", cfg.Kafka.GroupID),
		slog.String("clickhouse_addr", cfg.ClickHouse.Addr),
		slog.Int("batch_size", cfg.Batch.Size),
		slog.String("batch_timeout", cfg.Batch.Timeout.String()),
		slog.Int("retry_max_attempts", cfg.Batch.MaxAttempts))

	store, err := clickhouse.New(ctx, cfg.ClickHouse.Addr, cfg.ClickHouse.Database, cfg.ClickHouse.User, cfg.ClickHouse.Password)
	if err != nil {
		return fmt.Errorf("connect clickhouse: %w", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			log.Error("close clickhouse", slog.Any("error", err))
		}
	}()
	log.Info("clickhouse connected", slog.String("database", cfg.ClickHouse.Database))

	cons := consumer.New(cfg.Kafka.Brokers, cfg.Kafka.Topic, cfg.Kafka.GroupID, store, consumer.Settings{
		BatchSize:    cfg.Batch.Size,
		BatchTimeout: cfg.Batch.Timeout,
		MaxAttempts:  cfg.Batch.MaxAttempts,
	}, log)
	defer func() {
		if err := cons.Close(); err != nil {
			log.Error("close consumer", slog.Any("error", err))
		}
	}()

	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler.New(store, log).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return cons.Run(gctx)
	})

	g.Go(func() error {
		log.Info("http server started", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		<-gctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("http shutdown: %w", err)
		}
		log.Info("http server stopped")
		return nil
	})

	if err := g.Wait(); err != nil {
		return err
	}
	log.Info("service stopped")
	return nil
}
