package storages

import (
	"context"
	"errors"

	"github.com/shopspring/decimal"
)

var (
	ErrUserExists        = errors.New("user exists")
	ErrUserNotFound      = errors.New("user not found")
	ErrWalletNotFound    = errors.New("wallet not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

type Storage interface {
	CreateUser(ctx context.Context, u User) (int64, error)
	GetUserByUsername(ctx context.Context, username string) (User, error)

	GetBalances(ctx context.Context, userID int64) (map[string]decimal.Decimal, error)
	Deposit(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
	Withdraw(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
	Exchange(ctx context.Context, userID int64, from, to string, amountFrom, amountTo decimal.Decimal) (map[string]decimal.Decimal, error)

	Close()
}
