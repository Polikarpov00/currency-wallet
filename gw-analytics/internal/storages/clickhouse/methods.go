package clickhouse

import (
	"context"
	"fmt"

	"github.com/Polikarpov00/gw-analytics/internal/storages"
)

const insertDeliveries = `INSERT INTO deliveries (
	event_id, type, status, user_id, amount, currency, to_currency, to_amount,
	error, created_at, consumed_at, kafka_partition, kafka_offset)`

func (s *Storage) SaveEvents(ctx context.Context, events []storages.Event) error {
	if len(events) == 0 {
		return nil
	}

	batch, err := s.conn.PrepareBatch(ctx, insertDeliveries)
	if err != nil {
		return fmt.Errorf("prepare batch: %w", err)
	}
	defer batch.Close()

	for _, e := range events {

		err := batch.Append(
			e.EventID, e.Type, e.Status, e.UserID, e.Amount, e.Currency, e.ToCurrency, e.ToAmount,
			e.Error, e.CreatedAt, e.ConsumedAt, uint32(e.Partition), uint64(e.Offset),
		)
		if err != nil {
			return fmt.Errorf("append event %s: %w", e.EventID, err)
		}
	}

	if err := batch.Send(); err != nil {
		return fmt.Errorf("send batch of %d: %w", len(events), err)
	}
	return nil
}
