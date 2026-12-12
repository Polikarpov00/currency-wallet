package main

import (
	"flag"
	"log"
	"log/slog"

	"github.com/Polikarpov00/gw-exchanger/internal/config"
	"github.com/Polikarpov00/gw-exchanger/pkg/logger"
)

func main() {
	path := flag.String("c", "", "path to config file")
	flag.Parse()
	cfg, err := config.Load(*path)
	if err != nil {
		log.Fatalf("load path: %v", err)
	}
	log := logger.New(cfg.LogLevel)
	log.Debug("config loaded", slog.String("grpc_port", cfg.GRPCPort), slog.String("db_host", cfg.DB.Host))
}
