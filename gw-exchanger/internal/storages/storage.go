package storages

import "context"

type Storage interface {
	GetAllRates(ctx context.Context) (map[string]float64, error)
	GetRate(ctx context.Context, code string) (float64, error)
	Close()
}
