package service

import (
	"context"

	"github.com/Polikarpov00/gw-currency-wallet/internal/events"
	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/mock"
)

// balances — короткий алиас, чтобы не писать map[string]decimal.Decimal в каждом тесте.
type balances = map[string]decimal.Decimal

// mockStorage реализует UserStorage, WalletStorage и ExchangeStorage сразу.
type mockStorage struct {
	mock.Mock
}

func (m *mockStorage) CreateUser(ctx context.Context, u storages.User) (int64, error) {
	args := m.Called(ctx, u)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockStorage) GetUserByUsername(ctx context.Context, username string) (storages.User, error) {
	args := m.Called(ctx, username)
	return args.Get(0).(storages.User), args.Error(1)
}

func (m *mockStorage) GetBalances(ctx context.Context, userID int64) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx, userID)
	return balancesArg(args, 0), args.Error(1)
}

func (m *mockStorage) Deposit(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx, userID, currency, amount)
	return balancesArg(args, 0), args.Error(1)
}

func (m *mockStorage) Withdraw(ctx context.Context, userID int64, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx, userID, currency, amount)
	return balancesArg(args, 0), args.Error(1)
}

func (m *mockStorage) Exchange(ctx context.Context, userID int64, from, to string, amountFrom, amountTo decimal.Decimal) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx, userID, from, to, amountFrom, amountTo)
	return balancesArg(args, 0), args.Error(1)
}

// mockRates реализует RatesClient.
type mockRates struct {
	mock.Mock
}

func (m *mockRates) GetRates(ctx context.Context) (map[string]decimal.Decimal, error) {
	args := m.Called(ctx)
	return balancesArg(args, 0), args.Error(1)
}

// balancesArg достаёт map из ответа мока; nil в Return(...) превращается в nil-map, а не в панику.
func balancesArg(args mock.Arguments, i int) map[string]decimal.Decimal {
	v := args.Get(i)
	if v == nil {
		return nil
	}
	return v.(map[string]decimal.Decimal)
}

// dec — decimal из строки для тестов; паникует на опечатке, это нормально в тесте.
func dec(s string) decimal.Decimal {
	return decimal.RequireFromString(s)
}

// decEq — матчер для аргументов мока: decimal нельзя сравнивать через ==
// (1.5 и 1.50 — разные значения структуры), поэтому сравниваем через Equal.
func decEq(s string) any {
	want := dec(s)
	return mock.MatchedBy(func(d decimal.Decimal) bool { return d.Equal(want) })
}

// nopEvents — заглушка EventPublisher для тестов, где события не проверяем.
type nopEvents struct{}

func (nopEvents) Publish(context.Context, events.Event) {}

// recordEvents запоминает опубликованные события, чтобы тест мог их проверить.
type recordEvents struct {
	got []events.Event
}

func (r *recordEvents) Publish(_ context.Context, e events.Event) {
	r.got = append(r.got, e)
}
