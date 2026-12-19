package config

const (
	defaultHTTPPort      string = "8080"
	defaultLogLevel      string = "info"
	defaultDBHost        string = "localhost"
	defaultDBPort        string = "5432"
	defaultDBUser        string = "postgres"
	defaultDBPassword    string = "postgres"
	defaultDBName        string = "wallet"
	defaultDBSSLMode     string = "disable"
	defaultJWTTTL        string = "24h"
	defaultExchangerAddr string = "localhost:50051"
	defaultRatesCacheTTL string = "30s"
	defaultKafkaBrokers  string = "localhost:9094"
	defaultKafkaTopic    string = "wallet.events"
)
