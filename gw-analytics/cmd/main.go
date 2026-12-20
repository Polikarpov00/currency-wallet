package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Polikarpov00/gw-analytics/internal/config"
	"github.com/Polikarpov00/gw-analytics/internal/consumer"
	"github.com/Polikarpov00/gw-analytics/internal/storages/clickhouse"
	"github.com/Polikarpov00/gw-analytics/pkg/logger"
)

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

	if err := cons.Run(ctx); err != nil {
		return err
	}
	log.Info("consumer stopped")
	return nil
}
