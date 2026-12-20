CREATE TABLE IF NOT EXISTS events
(
    event_id   String,
    type       LowCardinality(String),
    status     LowCardinality(String),
    user_id    Int64,
    amount     Decimal(20, 2),
    currency   LowCardinality(String),
    error      String,
    created_at DateTime64(3, 'UTC')
)
ENGINE = ReplacingMergeTree
PARTITION BY toYYYYMM(created_at)
ORDER BY (created_at, event_id);