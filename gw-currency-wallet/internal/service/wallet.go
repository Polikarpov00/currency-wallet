package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/shopspring/decimal"
)

var (
	ErrInvalidAmount     = errors.New("invalid amount")
	ErrInvalidCurrency   = errors.New("invalid currency")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

var supportedCurrencies = map[string]struct{}{
	"USD": {},
	"RUB": {},
	"EUR": {},
}

var maxAmount = decimal.New(1, 12) // 1 000 000 000 000

type WalletStorage interface {
	GetBalances(ctx context.Context, userID int64) (map[string]decimal.Decimal, error)
	Deposit(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
	Withdraw(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
}

type WalletService struct {
	wallets WalletStorage
}

func NewWalletService(wallets WalletStorage) *WalletService {
	return &WalletService{wallets: wallets}
}

func (s *WalletService) GetBalances(ctx context.Context, userID int64) (map[string]decimal.Decimal, error) {
	balances, err := s.wallets.GetBalances(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get balances: %w", err)
	}
	return balances, nil
}

func (s *WalletService) Deposit(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	if err := validateOperation(currency, amount); err != nil {
		return nil, err
	}

	balances, err := s.wallets.Deposit(ctx, userID, currency, amount)
	if err != nil {
		if errors.Is(err, storages.ErrWalletNotFound) {
			return nil, ErrInvalidCurrency
		}
		return nil, fmt.Errorf("deposit: %w", err)
	}
	return balances, nil
}

func (s *WalletService) Withdraw(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	if err := validateOperation(currency, amount); err != nil {
		return nil, err
	}

	balances, err := s.wallets.Withdraw(ctx, userID, currency, amount)
	if err != nil {
		switch {
		case errors.Is(err, storages.ErrInsufficientFunds):
			return nil, ErrInsufficientFunds
		case errors.Is(err, storages.ErrWalletNotFound):
			return nil, ErrInvalidCurrency
		}
		return nil, fmt.Errorf("withdraw: %w", err)
	}
	return balances, nil
}

func validateOperation(currency string, amount decimal.Decimal) error {
	if _, ok := supportedCurrencies[currency]; !ok {
		return ErrInvalidCurrency
	}
	if !amount.IsPositive() || amount.GreaterThan(maxAmount) {
		return ErrInvalidAmount
	}

	if !amount.Equal(amount.Truncate(2)) {
		return ErrInvalidAmount
	}
	return nil
}
