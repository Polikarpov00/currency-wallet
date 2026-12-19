package config

import (
	"fmt"
	"os"
	"strings"
	"time"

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
	LogLevel      string
	HTTPPort      string
	JWTSecret     string
	JWTTTL        time.Duration
	ExchangerAddr string
	RatesCacheTTL time.Duration
	KafkaBrokers  []string
	KafkaTopic    string
	DB            DB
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
	ttlStr := getEnv("JWT_TTL", defaultJWTTTL)

	parsedTTL, err := time.ParseDuration(ttlStr)
	if err != nil {
		return nil, fmt.Errorf("parse JWT_TTL %q: %w", ttlStr, err)
	}

	cacheTTLStr := getEnv("RATES_CACHE_TTL", defaultRatesCacheTTL)
	parsedCacheTTL, err := time.ParseDuration(cacheTTLStr)
	if err != nil {
		return nil, fmt.Errorf("parse RATES_CACHE_TTL %q: %w", cacheTTLStr, err)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	cfg := &Config{
		LogLevel:      getEnv("LOG_LEVEL", defaultLogLevel),
		HTTPPort:      getEnv("HTTP_PORT", defaultHTTPPort),
		JWTSecret:     jwtSecret,
		JWTTTL:        parsedTTL,
		ExchangerAddr: getEnv("EXCHANGER_ADDR", defaultExchangerAddr),
		RatesCacheTTL: parsedCacheTTL,
		KafkaBrokers:  splitList(getEnv("KAFKA_BROKERS", defaultKafkaBrokers)),
		KafkaTopic:    getEnv("KAFKA_TOPIC", defaultKafkaTopic),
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

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
