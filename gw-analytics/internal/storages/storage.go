package storages

import "context"

type Storage interface {
	SaveEvents(ctx context.Context, events []Event) error
	EventCounts(ctx context.Context, q StatsQuery) ([]EventCount, error)
	Latency(ctx context.Context, q StatsQuery) ([]LatencyStats, error)
	Errors(ctx context.Context, q StatsQuery) ([]ErrorStats, error)
	Close() error
}
