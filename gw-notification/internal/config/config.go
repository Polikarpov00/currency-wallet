package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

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
	Batch       Batch
}

type Batch struct {
	Size        int
	Timeout     time.Duration
	MaxAttempts int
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

	batchSize, err := positiveInt("BATCH_SIZE", defaultBatchSize)
	if err != nil {
		return nil, err
	}
	maxAttempts, err := positiveInt("RETRY_MAX_ATTEMPTS", defaultRetryMaxAttempts)
	if err != nil {
		return nil, err
	}
	timeoutStr := getEnv("BATCH_TIMEOUT", defaultBatchTimeout)
	batchTimeout, err := time.ParseDuration(timeoutStr)
	if err != nil || batchTimeout <= 0 {
		return nil, fmt.Errorf("BATCH_TIMEOUT must be a positive duration (e.g. 1s), got %q", timeoutStr)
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
		Batch: Batch{
			Size:        batchSize,
			Timeout:     batchTimeout,
			MaxAttempts: maxAttempts,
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

func positiveInt(key, def string) (int, error) {
	str := getEnv(key, def)
	n, err := strconv.Atoi(str)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer, got %q", key, str)
	}
	return n, nil
}
