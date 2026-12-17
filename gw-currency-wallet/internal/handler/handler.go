package handler

import (
	"context"
	"log/slog"

	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/shopspring/decimal"
)

type AuthService interface {
	Register(ctx context.Context, username, email, password string) error
	Login(ctx context.Context, username, password string) (string, error)
	ParseToken(token string) (int64, error)
}

type WalletService interface {
	GetBalances(ctx context.Context, userID int64) (map[string]decimal.Decimal, error)
	Deposit(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
	Withdraw(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
}

type ExchangeService interface {
	GetRates(ctx context.Context) (map[string]decimal.Decimal, error)
	Exchange(ctx context.Context, userID int64, from, to string, amount decimal.Decimal) (service.ExchangeResult, error)
}

type Handler struct {
	auth     AuthService
	wallet   WalletService
	exchange ExchangeService
	log      *slog.Logger
}

func New(auth AuthService, wallet WalletService, exchange ExchangeService, log *slog.Logger) *Handler {
	return &Handler{auth: auth, wallet: wallet, exchange: exchange, log: log}
}
