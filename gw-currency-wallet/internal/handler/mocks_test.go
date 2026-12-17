package handler

import (
	"context"

	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/mock"
)

type balances = map[string]decimal.Decimal

type mockAuth struct{ mock.Mock }

func (m *mockAuth) Register(ctx context.Context, username, email, password string) error {
	return m.Called(ctx, username, email, password).Error(0)
}

func (m *mockAuth) Login(ctx context.Context, username, password string) (string, error) {
	args := m.Called(ctx, username, password)
	return args.String(0), args.Error(1)
}

func (m *mockAuth) ParseToken(token string) (int64, error) {
	args := m.Called(token)
	return args.Get(0).(int64), args.Error(1)
}

type mockWallet struct{ mock.Mock }

func (m *mockWallet) GetBalances(ctx context.Context, userID int64) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx, userID)
	return balancesArg(args, 0), args.Error(1)
}

func (m *mockWallet) Deposit(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx, userID, currency, amount)
	return balancesArg(args, 0), args.Error(1)
}

func (m *mockWallet) Withdraw(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx, userID, currency, amount)
	return balancesArg(args, 0), args.Error(1)
}

type mockExchange struct{ mock.Mock }

func (m *mockExchange) GetRates(ctx context.Context) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx)
	return balancesArg(args, 0), args.Error(1)
}

func (m *mockExchange) Exchange(ctx context.Context, userID int64, from, to string, amount decimal.Decimal) (service.ExchangeResult, error) {
	args := m.Called(ctx, userID, from, to, amount)
	return args.Get(0).(service.ExchangeResult), args.Error(1)
}

func balancesArg(args mock.Arguments, i int) map[string]decimal.Decimal {
	v := args.Get(i)
	if v == nil {
		return nil
	}
	return v.(map[string]decimal.Decimal)
}

func dec(s string) decimal.Decimal {
	return decimal.RequireFromString(s)
}

func decEq(s string) any {
	want := dec(s)
	return mock.MatchedBy(func(d decimal.Decimal) bool { return d.Equal(want) })
}
