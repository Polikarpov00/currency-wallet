CREATE MATERIALIZED VIEW IF NOT EXISTS events_mv TO events AS
SELECT event_id, type, status, user_id, amount, currency, error, created_at
FROM deliveries;