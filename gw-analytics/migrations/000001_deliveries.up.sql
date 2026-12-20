CREATE TABLE IF NOT EXISTS deliveries
(
    event_id        String,
    type            LowCardinality(String),
    status          LowCardinality(String),
    user_id         Int64,
    amount          Decimal(20, 2),
    currency        LowCardinality(String),
    to_currency     LowCardinality(String),
    to_amount       Decimal(20, 2),
    error           String,
    created_at      DateTime64(3, 'UTC'),
    consumed_at     DateTime64(3, 'UTC'),
    kafka_partition UInt32,
    kafka_offset    UInt64
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(consumed_at)
ORDER BY (consumed_at, event_id);