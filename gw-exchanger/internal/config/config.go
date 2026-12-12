package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type DB struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type Config struct {
	LogLevel string
	GRPCPort string
	DB       DB
}

func (db DB) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", db.User, db.Password, db.Host, db.Port, db.Name, db.SSLMode)
}

func Load(path string) (*Config, error) {
	if path != "" {
		if err := godotenv.Load(path); err != nil {
			return nil, fmt.Errorf("load config file %q: %w", path, err)
		}
	}
	cfg := &Config{
		LogLevel: getEnv("LOG_LEVEL", defaultLogLevel),
		GRPCPort: getEnv("GRPC_PORT", defaultGRPCPort),
		DB: DB{
			Host:     getEnv("DB_HOST", defaultDBHost),
			Port:     getEnv("DB_PORT", defaultDBPort),
			User:     getEnv("DB_USER", defaultDBUser),
			Password: getEnv("DB_PASSWORD", defaultDBPassword),
			Name:     getEnv("DB_NAME", defaultDBName),
			SSLMode:  getEnv("DB_SSLMODE", defaultDBSSLMode),
		},
	}

	return cfg, nil
}

func getEnv(key, def string) string {
	env := os.Getenv(key)
	if env == "" {
		return def
	}
	return env
}
