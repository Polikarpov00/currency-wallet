package service

import (
	"context"
	"testing"
	"time"

	"github.com/Polikarpov00/gw-currency-wallet/internal/events"
	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestDeposit_PublishesSuccessEvent(t *testing.T) {
	st := new(mockStorage)
	st.On("Deposit", mock.Anything, int64(7), "USD", decEq("50")).Return(balances{"USD": dec("50")}, nil).Once()
	rec := &recordEvents{}
	svc := NewWalletService(st, rec)

	_, err := svc.Deposit(context.Background(), 7, "USD", dec("50"))
	require.NoError(t, err)

	require.Len(t, rec.got, 1)
	e := rec.got[0]
	assert.Equal(t, events.TypeDeposit, e.Type)
	assert.Equal(t, events.StatusSuccess, e.Status)
	assert.Equal(t, int64(7), e.UserID)
	assert.Equal(t, "USD", e.Currency)
	assert.True(t, e.Amount.Equal(dec("50")))
	assert.NotEmpty(t, e.EventID)
	assert.Empty(t, e.Error)
	assert.WithinDuration(t, time.Now(), e.CreatedAt, time.Second)
}

func TestWithdraw_PublishesFailedEvent(t *testing.T) {
	st := new(mockStorage)
	st.On("Withdraw", mock.Anything, int64(7), "USD", decEq("30")).Return(nil, storages.ErrInsufficientFunds).Once()
	rec := &recordEvents{}
	svc := NewWalletService(st, rec)

	_, err := svc.Withdraw(context.Background(), 7, "USD", dec("30"))
	require.ErrorIs(t, err, ErrInsufficientFunds)

	require.Len(t, rec.got, 1)
	assert.Equal(t, events.TypeWithdraw, rec.got[0].Type)
	assert.Equal(t, events.StatusFailed, rec.got[0].Status)
	assert.Equal(t, ErrInsufficientFunds.Error(), rec.got[0].Error)
}

func TestExchange_PublishesEventWithToAmount(t *testing.T) {
	rc := new(mockRates)
	rc.On("GetRates", mock.Anything).Return(balances{"USD": dec("1"), "EUR": dec("0.9")}, nil).Once()
	st := new(mockStorage)
	st.On("Exchange", mock.Anything, int64(7), "USD", "EUR", decEq("100"), decEq("90")).
		Return(balances{"USD": dec("0"), "EUR": dec("90")}, nil).Once()
	rec := &recordEvents{}
	svc := NewExchangeService(rc, st, time.Minute, rec)

	_, err := svc.Exchange(context.Background(), 7, "USD", "EUR", dec("100"))
	require.NoError(t, err)

	require.Len(t, rec.got, 1)
	e := rec.got[0]
	assert.Equal(t, events.TypeExchange, e.Type)
	assert.Equal(t, events.StatusSuccess, e.Status)
	assert.Equal(t, "EUR", e.ToCurrency)
	assert.True(t, e.ToAmount.Equal(dec("90")))
}
