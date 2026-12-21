package clickhouse

import (
	"context"
	"fmt"

	"github.com/Polikarpov00/gw-analytics/internal/storages"
)

var intervals = map[storages.Period]string{
	storages.PeriodMinute:      "INTERVAL 1 MINUTE",
	storages.PeriodFiveMinutes: "INTERVAL 5 MINUTE",
	storages.PeriodHour:        "INTERVAL 1 HOUR",
	storages.PeriodDay:         "INTERVAL 1 DAY",
	storages.PeriodWeek:        "INTERVAL 1 WEEK",
}

func bucketExpr(column string, p storages.Period) (string, error) {
	iv, ok := intervals[p]
	if !ok {
		return "", fmt.Errorf("unknown period %q", p)
	}
	return fmt.Sprintf("toDateTime(toStartOfInterval(%s, %s), 'UTC')", column, iv), nil
}

const eventCountsSQL = `
SELECT %s AS bucket, type, status, count() AS cnt
FROM events FINAL
WHERE created_at >= ? AND created_at < ?
GROUP BY bucket, type, status
ORDER BY bucket, type, status`

func (s *Storage) EventCounts(ctx context.Context, q storages.StatsQuery) ([]storages.EventCount, error) {
	bucket, err := bucketExpr("created_at", q.Period)
	if err != nil {
		return nil, err
	}
	rows, err := s.conn.Query(ctx, fmt.Sprintf(eventCountsSQL, bucket), q.From, q.To)
	if err != nil {
		return nil, fmt.Errorf("query event counts: %w", err)
	}
	defer rows.Close()

	var out []storages.EventCount
	for rows.Next() {
		var r storages.EventCount
		if err := rows.Scan(&r.Bucket, &r.Type, &r.Status, &r.Count); err != nil {
			return nil, fmt.Errorf("scan event count: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

const latencySQL = `
SELECT
	%s AS bucket,
	count() AS events,
	avg(latency_ms),
	quantile(0.5)(latency_ms),
	quantile(0.95)(latency_ms),
	quantile(0.99)(latency_ms),
	max(latency_ms)
FROM (
	SELECT
		event_id,
		min(created_at) AS created,
		dateDiff('millisecond', min(created_at), min(consumed_at)) AS latency_ms
	FROM deliveries
	WHERE created_at >= ? AND created_at < ?
	GROUP BY event_id
)
GROUP BY bucket
ORDER BY bucket`

func (s *Storage) Latency(ctx context.Context, q storages.StatsQuery) ([]storages.LatencyStats, error) {
	bucket, err := bucketExpr("created", q.Period)
	if err != nil {
		return nil, err
	}
	rows, err := s.conn.Query(ctx, fmt.Sprintf(latencySQL, bucket), q.From, q.To)
	if err != nil {
		return nil, fmt.Errorf("query latency: %w", err)
	}
	defer rows.Close()

	var out []storages.LatencyStats
	for rows.Next() {
		var r storages.LatencyStats
		if err := rows.Scan(&r.Bucket, &r.Events, &r.AvgMs, &r.P50Ms, &r.P95Ms, &r.P99Ms, &r.MaxMs); err != nil {
			return nil, fmt.Errorf("scan latency: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Ошибки и повторы считаем по deliveries (там есть все доставки, включая повторные):
//
//	events       — уникальные события;
//	failed       — из них неуспешные (status = 'failed');
//	deliveries   — все доставки;
//	redeliveries — лишние доставки = deliveries - events.
const errorsSQL = `
SELECT
	%s AS bucket,
	uniqExact(event_id) AS unique_events,
	uniqExactIf(event_id, status = 'failed') AS failed_events,
	failed_events / unique_events AS error_rate,
	count() AS all_deliveries,
	toUInt64(all_deliveries - unique_events) AS redeliveries, -- UInt64 - UInt64 в ClickHouse = Int64
	redeliveries / all_deliveries AS retry_rate
FROM deliveries
WHERE created_at >= ? AND created_at < ?
GROUP BY bucket
ORDER BY bucket`

func (s *Storage) Errors(ctx context.Context, q storages.StatsQuery) ([]storages.ErrorStats, error) {
	bucket, err := bucketExpr("created_at", q.Period)
	if err != nil {
		return nil, err
	}
	rows, err := s.conn.Query(ctx, fmt.Sprintf(errorsSQL, bucket), q.From, q.To)
	if err != nil {
		return nil, fmt.Errorf("query errors: %w", err)
	}
	defer rows.Close()

	var out []storages.ErrorStats
	for rows.Next() {
		var r storages.ErrorStats
		if err := rows.Scan(&r.Bucket, &r.Events, &r.Failed, &r.ErrorRate,
			&r.Deliveries, &r.Redeliveries, &r.RetryRate); err != nil {
			return nil, fmt.Errorf("scan errors: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
