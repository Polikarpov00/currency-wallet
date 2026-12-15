package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/Polikarpov00/gw-currency-wallet/internal/config"
	"github.com/Polikarpov00/gw-currency-wallet/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	path := flag.String("c", "", "path to config file")
	flag.Parse()
	cfg, err := config.Load(*path)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	log := logger.New(cfg.LogLevel)
	slog.SetDefault(log)
	log.Info("config loaded", slog.String("http_port", cfg.HTTPPort), slog.String("db_name", cfg.DB.Name))

	return nil
}
