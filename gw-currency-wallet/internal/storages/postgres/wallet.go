package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func getBalances(ctx context.Context, q querier, userID int64) (map[string]decimal.Decimal, error) {
	rows, err := q.Query(ctx,
		`SELECT currency, balance
		 FROM wallets
		 WHERE user_id = $1`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("select balances: %w", err)
	}
	defer rows.Close()

	balances := make(map[string]decimal.Decimal)
	for rows.Next() {
		var (
			currency string
			balance  decimal.Decimal
		)
		if err := rows.Scan(&currency, &balance); err != nil {
			return nil, fmt.Errorf("scan balance: %w", err)
		}
		balances[currency] = balance
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate balances: %w", err)
	}

	return balances, nil
}

func (s *Storage) GetBalances(ctx context.Context, userID int64) (map[string]decimal.Decimal, error) {
	return getBalances(ctx, s.pool, userID)
}

func (s *Storage) Deposit(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx,
		`UPDATE wallets
		 SET balance = balance + $3
		 WHERE user_id = $1 AND currency = $2`,
		userID, currency, amount,
	)
	if err != nil {
		return nil, fmt.Errorf("update balance: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, storages.ErrWalletNotFound
	}

	balances, err := getBalances(ctx, tx, userID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return balances, nil
}

func (s *Storage) Withdraw(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var balance decimal.Decimal
	err = tx.QueryRow(ctx,
		`SELECT balance
		 FROM wallets
		 WHERE user_id = $1 AND currency = $2
		 FOR UPDATE`,
		userID, currency,
	).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storages.ErrWalletNotFound
		}
		return nil, fmt.Errorf("select balance: %w", err)
	}

	if balance.LessThan(amount) {
		return nil, storages.ErrInsufficientFunds
	}

	_, err = tx.Exec(ctx,
		`UPDATE wallets
		 SET balance = balance - $3
		 WHERE user_id = $1 AND currency = $2`,
		userID, currency, amount,
	)
	if err != nil {
		return nil, fmt.Errorf("update balance: %w", err)
	}

	balances, err := getBalances(ctx, tx, userID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return balances, nil
}

func (s *Storage) Exchange(ctx context.Context, userID int64, from, to string, amountFrom, amountTo decimal.Decimal) (map[string]decimal.Decimal, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx,
		`SELECT currency, balance
		 FROM wallets
		 WHERE user_id = $1 AND currency IN ($2, $3)
		 ORDER BY currency
		 FOR UPDATE`,
		userID, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("lock wallets: %w", err)
	}
	locked := make(map[string]decimal.Decimal, 2)
	for rows.Next() {
		var (
			currency string
			balance  decimal.Decimal
		)
		if err := rows.Scan(&currency, &balance); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan wallet: %w", err)
		}
		locked[currency] = balance
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate wallets: %w", err)
	}

	fromBalance, okFrom := locked[from]
	_, okTo := locked[to]
	if !okFrom || !okTo {
		return nil, storages.ErrWalletNotFound
	}
	if fromBalance.LessThan(amountFrom) {
		return nil, storages.ErrInsufficientFunds
	}

	_, err = tx.Exec(ctx,
		`UPDATE wallets
		 SET balance = CASE currency
		                   WHEN $2 THEN balance - $4
		                   WHEN $3 THEN balance + $5
		               END
		 WHERE user_id = $1 AND currency IN ($2, $3)`,
		userID, from, to, amountFrom, amountTo,
	)
	if err != nil {
		return nil, fmt.Errorf("update balances: %w", err)
	}

	balances, err := getBalances(ctx, tx, userID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return balances, nil
}
