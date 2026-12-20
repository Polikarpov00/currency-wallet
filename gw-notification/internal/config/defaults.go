package config

const (
	defaultLogLevel         string = "info"
	defaultKafkaBrokers     string = "localhost:9094"
	defaultKafkaTopic       string = "wallet.events"
	defaultKafkaGroupID     string = "gw-notification"
	defaultMongoURI         string = "mongodb://localhost:27017"
	defaultMongoDatabase    string = "notification"
	defaultMongoCollection  string = "large_transfers"
	defaultLargeAmount      string = "30000"
	defaultBatchSize        string = "100"
	defaultBatchTimeout     string = "1s"
	defaultRetryMaxAttempts string = "5"
)
