package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Kafka struct {
	Brokers []string
	Topic   string
	GroupID string
}

type ClickHouse struct {
	Addr     string
	Database string
	User     string
	Password string
}

type Batch struct {
	Size        int
	Timeout     time.Duration
	MaxAttempts int
}

type Config struct {
	LogLevel   string
	HTTPPort   string
	Kafka      Kafka
	ClickHouse ClickHouse
	Batch      Batch
}

func Load(path string) (*Config, error) {
	if path != "" {
		if err := godotenv.Load(path); err != nil {
			return nil, fmt.Errorf("load config file %q: %w", path, err)
		}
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
		LogLevel: getEnv("LOG_LEVEL", defaultLogLevel),
		HTTPPort: getEnv("HTTP_PORT", defaultHTTPPort),
		Kafka: Kafka{
			Brokers: splitList(getEnv("KAFKA_BROKERS", defaultKafkaBrokers)),
			Topic:   getEnv("KAFKA_TOPIC", defaultKafkaTopic),
			GroupID: getEnv("KAFKA_GROUP_ID", defaultKafkaGroupID),
		},
		ClickHouse: ClickHouse{
			Addr:     getEnv("CLICKHOUSE_ADDR", defaultClickHouseAddr),
			Database: getEnv("CLICKHOUSE_DATABASE", defaultClickHouseDatabase),
			User:     getEnv("CLICKHOUSE_USER", defaultClickHouseUser),
			Password: getEnv("CLICKHOUSE_PASSWORD", defaultClickHousePassword),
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
