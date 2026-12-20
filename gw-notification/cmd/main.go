package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Polikarpov00/gw-notification/internal/config"
	"github.com/Polikarpov00/gw-notification/internal/consumer"
	"github.com/Polikarpov00/gw-notification/internal/storages/mongo"
	"github.com/Polikarpov00/gw-notification/pkg/logger"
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
		slog.String("large_amount", cfg.LargeAmount.String()),
		slog.Int("batch_size", cfg.Batch.Size),
		slog.String("batch_timeout", cfg.Batch.Timeout.String()),
		slog.Int("retry_max_attempts", cfg.Batch.MaxAttempts))

	store, err := mongo.New(ctx, cfg.Mongo.URI, cfg.Mongo.Database, cfg.Mongo.Collection)
	if err != nil {
		return fmt.Errorf("connect mongo: %w", err)
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := store.Close(closeCtx); err != nil {
			log.Error("close mongo", slog.Any("error", err))
		}
	}()
	log.Info("mongo connected", slog.String("database", cfg.Mongo.Database))

	cons := consumer.New(cfg.Kafka.Brokers, cfg.Kafka.Topic, cfg.Kafka.GroupID, store, consumer.Settings{
		LargeAmount:  cfg.LargeAmount,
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
