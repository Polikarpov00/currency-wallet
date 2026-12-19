package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Курсы к USD, как их отдаёт exchanger.
func testRates() balances {
	return balances{"USD": dec("1"), "RUB": dec("90"), "EUR": dec("0.9")}
}

func TestGetRates(t *testing.T) {
	t.Run("ok and cached", func(t *testing.T) {
		rc, st := new(mockRates), new(mockStorage)
		rc.On("GetRates", mock.Anything).Return(testRates(), nil).Once()
		svc := NewExchangeService(rc, st, time.Minute, nopEvents{})

		got, err := svc.GetRates(context.Background())

		require.NoError(t, err)
		assert.Equal(t, testRates(), got)
		cached, ok := svc.cache.get()
		assert.True(t, ok, "rates must be put into cache")
		assert.Equal(t, testRates(), cached)
		rc.AssertExpectations(t)
	})

	t.Run("exchanger down", func(t *testing.T) {
		rc, st := new(mockRates), new(mockStorage)
		rc.On("GetRates", mock.Anything).Return(nil, errors.New("unavailable")).Once()
		svc := NewExchangeService(rc, st, time.Minute, nopEvents{})

		_, err := svc.GetRates(context.Background())

		assert.ErrorIs(t, err, ErrRatesUnavailable)
		rc.AssertExpectations(t)
	})
}

func TestExchange_Success(t *testing.T) {
	tests := []struct {
		name          string
		from, to      string
		amount        string
		wantExchanged string
	}{
		{"USD->RUB", "USD", "RUB", "100", "9000"},
		{"RUB->USD", "RUB", "USD", "100", "1.11"}, // 1.111… — отбрасываем, а не округляем
		{"EUR->RUB", "EUR", "RUB", "10", "1000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rc, st := new(mockRates), new(mockStorage)
			rc.On("GetRates", mock.Anything).Return(testRates(), nil).Once()
			newBal := balances{tt.from: dec("0"), tt.to: dec(tt.wantExchanged)}
			st.On("Exchange", mock.Anything, int64(7), tt.from, tt.to, decEq(tt.amount), decEq(tt.wantExchanged)).
				Return(newBal, nil).Once()
			svc := NewExchangeService(rc, st, time.Minute, nopEvents{})

			res, err := svc.Exchange(context.Background(), 7, tt.from, tt.to, dec(tt.amount))

			require.NoError(t, err)
			assert.True(t, res.ExchangedAmount.Equal(dec(tt.wantExchanged)), "got %s", res.ExchangedAmount)
			assert.Equal(t, newBal, res.NewBalance)
			rc.AssertExpectations(t)
			st.AssertExpectations(t)
		})
	}
}

func TestExchange_UsesCache(t *testing.T) {
	rc, st := new(mockRates), new(mockStorage)
	rc.On("GetRates", mock.Anything).Return(testRates(), nil).Once() // ровно один поход в exchanger
	st.On("Exchange", mock.Anything, int64(7), "USD", "RUB", mock.Anything, mock.Anything).Return(balances{}, nil).Twice()
	svc := NewExchangeService(rc, st, time.Minute, nopEvents{})

	_, err := svc.Exchange(context.Background(), 7, "USD", "RUB", dec("1"))
	require.NoError(t, err)
	_, err = svc.Exchange(context.Background(), 7, "USD", "RUB", dec("1"))
	require.NoError(t, err)

	rc.AssertExpectations(t) // второй вызов GetRates уронил бы тест ещё в Called(...)
}

func TestExchange_InvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
		amount   string
		wantErr  error
	}{
		{"same currency", "USD", "USD", "10", ErrInvalidCurrency},
		{"unknown to", "USD", "GBP", "10", ErrInvalidCurrency},
		{"unknown from", "GBP", "USD", "10", ErrInvalidCurrency},
		{"zero amount", "USD", "RUB", "0", ErrInvalidAmount},
		{"rounds to zero", "RUB", "USD", "0.01", ErrInvalidAmount}, // 0.01/90 → 0.00
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rc, st := new(mockRates), new(mockStorage)
			rc.On("GetRates", mock.Anything).Return(testRates(), nil).Maybe() // для части кейсов до курсов не дойдёт
			svc := NewExchangeService(rc, st, time.Minute, nopEvents{})

			_, err := svc.Exchange(context.Background(), 7, tt.from, tt.to, dec(tt.amount))

			assert.ErrorIs(t, err, tt.wantErr)
			st.AssertNotCalled(t, "Exchange", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestExchange_Errors(t *testing.T) {
	dbErr := errors.New("connection refused")

	tests := []struct {
		name       string
		rates      balances
		ratesErr   error
		storageErr error
		wantErr    error
	}{
		{"exchanger down", nil, errors.New("unavailable"), nil, ErrRatesUnavailable},
		{"rate missing", balances{"USD": dec("1")}, nil, nil, ErrRatesUnavailable},
		{"zero rate", balances{"USD": dec("1"), "RUB": dec("0")}, nil, nil, ErrRatesUnavailable},
		{"insufficient funds", testRates(), nil, storages.ErrInsufficientFunds, ErrInsufficientFunds},
		{"wallet not found", testRates(), nil, storages.ErrWalletNotFound, ErrInvalidCurrency},
		{"db failure", testRates(), nil, dbErr, dbErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rc, st := new(mockRates), new(mockStorage)
			rc.On("GetRates", mock.Anything).Return(tt.rates, tt.ratesErr).Once()
			st.On("Exchange", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return(nil, tt.storageErr).Maybe()
			svc := NewExchangeService(rc, st, time.Minute, nopEvents{})

			_, err := svc.Exchange(context.Background(), 7, "USD", "RUB", dec("10"))

			assert.ErrorIs(t, err, tt.wantErr)
			rc.AssertExpectations(t)
		})
	}
}
