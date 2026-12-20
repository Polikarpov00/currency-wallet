package storages

import "context"

type Storage interface {
	SaveEvents(ctx context.Context, events []Event) error
	Close() error
}
