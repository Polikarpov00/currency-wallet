package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Polikarpov00/gw-exchanger/internal/storages"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) GetAllRates(ctx context.Context) (map[string]float64, error) {
	rows, err := s.pool.Query(ctx, "SELECT code, rate FROM currencies")
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	rates := make(map[string]float64)

	for rows.Next() {
		var code string
		var rate float64
		err = rows.Scan(&code, &rate)
		if err != nil {
			return nil, fmt.Errorf("scan rows: %w", err)
		}
		rates[code] = rate
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}

	return rates, nil
}

func (s *Storage) GetRate(ctx context.Context, code string) (float64, error) {
	var rate float64
	err := s.pool.QueryRow(ctx, "SELECT rate FROM currencies WHERE code = $1", code).Scan(&rate)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, storages.ErrCurrencyNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("get rate %s: %w", code, err)
	}
	return rate, nil
}
