package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/shopspring/decimal"
)

type Kafka struct {
	Brokers []string
	Topic   string
	GroupID string
}

type Mongo struct {
	URI        string
	Database   string
	Collection string
}

type Config struct {
	LogLevel    string
	LargeAmount decimal.Decimal // порог «крупного» перевода, включительно
	Kafka       Kafka
	Mongo       Mongo
}

func Load(path string) (*Config, error) {
	if path != "" {
		if err := godotenv.Load(path); err != nil {
			return nil, fmt.Errorf("load config file %q: %w", path, err)
		}
	}

	amountStr := getEnv("LARGE_AMOUNT", defaultLargeAmount)
	largeAmount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return nil, fmt.Errorf("parse LARGE_AMOUNT %q: %w", amountStr, err)
	}
	if !largeAmount.IsPositive() {
		return nil, fmt.Errorf("LARGE_AMOUNT must be positive, got %s", amountStr)
	}

	cfg := &Config{
		LogLevel:    getEnv("LOG_LEVEL", defaultLogLevel),
		LargeAmount: largeAmount,
		Kafka: Kafka{
			Brokers: splitList(getEnv("KAFKA_BROKERS", defaultKafkaBrokers)),
			Topic:   getEnv("KAFKA_TOPIC", defaultKafkaTopic),
			GroupID: getEnv("KAFKA_GROUP_ID", defaultKafkaGroupID),
		},
		Mongo: Mongo{
			URI:        getEnv("MONGO_URI", defaultMongoURI),
			Database:   getEnv("MONGO_DATABASE", defaultMongoDatabase),
			Collection: getEnv("MONGO_COLLECTION", defaultMongoCollection),
		},
	}
	if len(cfg.Kafka.Brokers) == 0 {
		return nil, fmt.Errorf("KAFKA_BROKERS is empty")
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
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
