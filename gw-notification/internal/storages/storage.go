package storages

import "context"

type Storage interface {
	SaveTransfers(ctx context.Context, ts []Transfer) (duplicates []string, err error)
	Close(ctx context.Context) error
}
