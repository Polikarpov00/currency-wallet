package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ storages.Storage = (*Storage)(nil)

type Storage struct {
	pool *pgxpool.Pool
}

func (s *Storage) Close() {
	s.pool.Close()
}

func New(ctx context.Context, dsn string) (*Storage, error) {
	poolSettings, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	newPool, err := pgxpool.NewWithConfig(ctx, poolSettings)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	err = newPool.Ping(pingCtx)
	if err != nil {
		newPool.Close()
		return nil, fmt.Errorf("ping pool: %w", err)
	}

	return &Storage{pool: newPool}, nil
}
