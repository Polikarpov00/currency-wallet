package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestValidateOperation(t *testing.T) {
	tests := []struct {
		name     string
		currency string
		amount   string
		wantErr  error // nil — валидно
	}{
		{"ok", "USD", "100.50", nil},
		{"min amount", "RUB", "0.01", nil},
		{"max amount", "EUR", "1000000000000", nil},
		{"unknown currency", "GBP", "10", ErrInvalidCurrency},
		{"lowercase currency", "usd", "10", ErrInvalidCurrency},
		{"empty currency", "", "10", ErrInvalidCurrency},
		{"zero", "USD", "0", ErrInvalidAmount},
		{"negative", "USD", "-5", ErrInvalidAmount},
		{"too big", "USD", "1000000000000.01", ErrInvalidAmount},
		{"three decimals", "USD", "1.005", ErrInvalidAmount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOperation(tt.currency, dec(tt.amount))
			if tt.wantErr == nil {
				assert.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestDeposit_Success(t *testing.T) {
	st := new(mockStorage)
	want := balances{"USD": dec("150"), "RUB": dec("0"), "EUR": dec("0")}
	st.On("Deposit", mock.Anything, int64(7), "USD", decEq("50")).Return(want, nil).Once()
	svc := NewWalletService(st, nopEvents{})

	got, err := svc.Deposit(context.Background(), 7, "USD", dec("50"))

	require.NoError(t, err)
	assert.Equal(t, want, got)
	st.AssertExpectations(t)
}

func TestDeposit_InvalidInput_DoesNotTouchStorage(t *testing.T) {
	st := new(mockStorage) // ни одного On(...): любой вызов хранилища уронит тест
	svc := NewWalletService(st, nopEvents{})

	_, err := svc.Deposit(context.Background(), 7, "GBP", dec("50"))
	assert.ErrorIs(t, err, ErrInvalidCurrency)

	_, err = svc.Deposit(context.Background(), 7, "USD", dec("-1"))
	assert.ErrorIs(t, err, ErrInvalidAmount)

	st.AssertNotCalled(t, "Deposit", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestWithdraw(t *testing.T) {
	dbErr := errors.New("connection refused")

	tests := []struct {
		name       string
		storageRet balances
		storageErr error
		wantErr    error
	}{
		{"ok", balances{"USD": dec("70")}, nil, nil},
		{"insufficient funds", nil, storages.ErrInsufficientFunds, ErrInsufficientFunds},
		{"wallet not found", nil, storages.ErrWalletNotFound, ErrInvalidCurrency},
		{"db failure", nil, dbErr, dbErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := new(mockStorage)
			st.On("Withdraw", mock.Anything, int64(7), "USD", decEq("30")).Return(tt.storageRet, tt.storageErr).Once()
			svc := NewWalletService(st, nopEvents{})

			got, err := svc.Withdraw(context.Background(), 7, "USD", dec("30"))

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.storageRet, got)
			}
			st.AssertExpectations(t)
		})
	}
}
