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

	"github.com/Polikarpov00/gw-currency-wallet/internal/config"
	"github.com/Polikarpov00/gw-currency-wallet/internal/events"
	"github.com/Polikarpov00/gw-currency-wallet/internal/exchanger"
	"github.com/Polikarpov00/gw-currency-wallet/internal/handler"
	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/Polikarpov00/gw-currency-wallet/internal/storages/postgres"
	"github.com/Polikarpov00/gw-currency-wallet/pkg/logger"
	"github.com/gin-gonic/gin"
)

// @title						gw-currency-wallet API
// @version					1.0
// @description				Кошелёк: регистрация, баланс, пополнение, вывод и обмен валют.
// @BasePath					/api/v1
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Введи: Bearer <токен из /login>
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
	log.Info("config loaded", slog.String("http_port", cfg.HTTPPort), slog.String("db_name", cfg.DB.Name))

	store, err := postgres.New(ctx, cfg.DB.DSN())
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer store.Close()
	log.Info("db connected")

	rates, err := exchanger.New(cfg.ExchangerAddr)
	if err != nil {
		return fmt.Errorf("create exchanger client: %w", err)
	}
	defer rates.Close()

	publisher := events.NewKafkaPublisher(cfg.KafkaBrokers, cfg.KafkaTopic, log)
	defer func() {
		if err := publisher.Close(); err != nil {
			log.Error("close kafka publisher", slog.Any("error", err))
		}
	}()
	log.Info("kafka publisher ready", slog.Any("brokers", cfg.KafkaBrokers), slog.String("topic", cfg.KafkaTopic))

	auth := service.NewAuthService(store, cfg.JWTSecret, cfg.JWTTTL)
	wallet := service.NewWalletService(store, publisher)
	exch := service.NewExchangeService(rates, store, cfg.RatesCacheTTL, publisher)
	h := handler.New(auth, wallet, exch, log)

	gin.SetMode(gin.ReleaseMode)
	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           h.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server started", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutting down")
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	log.Info("server stopped")
	return nil
}
