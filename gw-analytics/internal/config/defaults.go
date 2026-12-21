package config

const (
	defaultLogLevel           string = "info"
	defaultHTTPPort           string = "8082"
	defaultKafkaBrokers       string = "localhost:9094"
	defaultKafkaTopic         string = "wallet.events"
	defaultKafkaGroupID       string = "gw-analytics"
	defaultClickHouseAddr     string = "localhost:9000"
	defaultClickHouseDatabase string = "analytics"
	defaultClickHouseUser     string = "analytics"
	defaultClickHousePassword string = "analytics"
	defaultBatchSize          string = "1000"
	defaultBatchTimeout       string = "1s"
	defaultRetryMaxAttempts   string = "5"
)
