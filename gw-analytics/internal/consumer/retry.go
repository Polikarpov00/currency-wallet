package consumer

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

const maxRetryDelay = 10 * time.Second

func retry(ctx context.Context, attempts int, delay time.Duration, log *slog.Logger, fn func() error) error {
	for attempt := 1; ; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}
		if attempt >= attempts {
			return fmt.Errorf("gave up after %d attempts: %w", attempt, err)
		}
		log.Warn("attempt failed, will retry",
			slog.Int("attempt", attempt),
			slog.String("retry_in", delay.String()),
			slog.Any("error", err))

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = min(delay*2, maxRetryDelay)
	}
}
