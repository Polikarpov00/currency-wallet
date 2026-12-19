package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Polikarpov00/gw-currency-wallet/internal/events"
	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/shopspring/decimal"
)

var ErrRatesUnavailable = errors.New("exchange rates unavailable")

type RatesClient interface {
	GetRates(ctx context.Context) (map[string]decimal.Decimal, error)
}

type ExchangeStorage interface {
	Exchange(ctx context.Context, userID int64, from, to string, amountFrom, amountTo decimal.Decimal) (map[string]decimal.Decimal, error)
}

type ExchangeResult struct {
	ExchangedAmount decimal.Decimal
	NewBalance      map[string]decimal.Decimal
}

type ExchangeService struct {
	rates   RatesClient
	wallets ExchangeStorage
	cache   *rateCache
	events  EventPublisher
}

func NewExchangeService(rates RatesClient, wallets ExchangeStorage, cacheTTL time.Duration, events EventPublisher) *ExchangeService {
	return &ExchangeService{
		rates:   rates,
		wallets: wallets,
		cache:   newRateCache(cacheTTL),
		events:  events,
	}
}

func (s *ExchangeService) GetRates(ctx context.Context) (map[string]decimal.Decimal, error) {
	rates, err := s.rates.GetRates(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRatesUnavailable, err)
	}
	s.cache.set(rates)
	return rates, nil
}

func (s *ExchangeService) cachedRates(ctx context.Context) (map[string]decimal.Decimal, error) {
	if rates, ok := s.cache.get(); ok {
		return rates, nil
	}
	return s.GetRates(ctx)
}

func (s *ExchangeService) Exchange(ctx context.Context, userID int64, from, to string, amount decimal.Decimal) (_ ExchangeResult, err error) {
	var exchanged decimal.Decimal
	defer func() {
		e := events.New(events.TypeExchange, userID, from, amount, err)
		e.ToCurrency = to
		if err == nil {
			e.ToAmount = exchanged
		}
		s.events.Publish(ctx, e)
	}()

	if err := validateOperation(from, amount); err != nil {
		return ExchangeResult{}, err
	}
	if _, ok := supportedCurrencies[to]; !ok || from == to {
		return ExchangeResult{}, ErrInvalidCurrency
	}

	rates, err := s.cachedRates(ctx)
	if err != nil {
		return ExchangeResult{}, err
	}

	rateFrom, okFrom := rates[from]
	rateTo, okTo := rates[to]
	if !okFrom || !okTo || !rateFrom.IsPositive() || !rateTo.IsPositive() {
		return ExchangeResult{}, fmt.Errorf("%w: no valid rate for %s/%s", ErrRatesUnavailable, from, to)
	}

	exchanged = amount.Mul(rateTo).Div(rateFrom).Truncate(2)
	if !exchanged.IsPositive() {
		return ExchangeResult{}, ErrInvalidAmount
	}

	balances, err := s.wallets.Exchange(ctx, userID, from, to, amount, exchanged)
	if err != nil {
		switch {
		case errors.Is(err, storages.ErrInsufficientFunds):
			return ExchangeResult{}, ErrInsufficientFunds
		case errors.Is(err, storages.ErrWalletNotFound):
			return ExchangeResult{}, ErrInvalidCurrency
		}
		return ExchangeResult{}, fmt.Errorf("exchange: %w", err)
	}

	return ExchangeResult{ExchangedAmount: exchanged, NewBalance: balances}, nil
}
