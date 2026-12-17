package storages

import (
	"context"
	"errors"
)

var ErrCurrencyNotFound = errors.New("currency not found")

type Storage interface {
	GetAllRates(ctx context.Context) (map[string]float64, error)
	GetRate(ctx context.Context, code string) (float64, error)
	Close()
}
