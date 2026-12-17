package handler

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/stretchr/testify/assert"
)

func TestGetBalance(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		e := newTestEnv(t)
		e.wallet.On("GetBalances", anyCtx, testUserID).
			Return(balances{"USD": dec("100.5"), "RUB": dec("0"), "EUR": dec("7.25")}, nil).Once()

		w := e.do(http.MethodGet, "/api/v1/balance", "", bearer(validToken))

		assert.Equal(t, http.StatusOK, w.Code)
		// JSONEq сравнивает смысл JSON, а не строки: порядок ключей и пробелы не важны.
		assert.JSONEq(t, `{"balance":{"USD":100.5,"RUB":0,"EUR":7.25}}`, w.Body.String())
	})

	t.Run("internal error", func(t *testing.T) {
		e := newTestEnv(t)
		e.wallet.On("GetBalances", anyCtx, testUserID).Return(nil, errors.New("db down")).Once()

		w := e.do(http.MethodGet, "/api/v1/balance", "", bearer(validToken))

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestDeposit(t *testing.T) {
	const okBody = `{"amount":50.25,"currency":"USD"}`

	tests := []struct {
		name       string
		body       string
		svcRet     balances
		svcErr     error
		callsSvc   bool
		wantStatus int
	}{
		{"ok", okBody, balances{"USD": dec("150.25")}, nil, true, http.StatusOK},
		{"invalid amount", okBody, nil, service.ErrInvalidAmount, true, http.StatusBadRequest},
		{"invalid currency", okBody, nil, service.ErrInvalidCurrency, true, http.StatusBadRequest},
		{"internal error", okBody, nil, errors.New("db down"), true, http.StatusInternalServerError},
		{"no currency", `{"amount":10}`, nil, nil, false, http.StatusBadRequest},
		{"amount is text", `{"amount":"abc","currency":"USD"}`, nil, nil, false, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv(t)
			if tt.callsSvc {
				e.wallet.On("Deposit", anyCtx, testUserID, "USD", decEq("50.25")).Return(tt.svcRet, tt.svcErr).Once()
			}

			w := e.do(http.MethodPost, "/api/v1/wallet/deposit", tt.body, bearer(validToken))

			assert.Equal(t, tt.wantStatus, w.Code)
			if tt.wantStatus == http.StatusOK {
				assert.JSONEq(t, `{"message":"Account topped up successfully","new_balance":{"USD":150.25}}`, w.Body.String())
			}
		})
	}
}

func TestWithdraw(t *testing.T) {
	const okBody = `{"amount":30,"currency":"RUB"}`

	tests := []struct {
		name       string
		svcRet     balances
		svcErr     error
		wantStatus int
	}{
		{"ok", balances{"RUB": dec("70")}, nil, http.StatusOK},
		{"insufficient funds", nil, service.ErrInsufficientFunds, http.StatusBadRequest},
		{"invalid amount", nil, service.ErrInvalidAmount, http.StatusBadRequest},
		{"internal error", nil, errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv(t)
			e.wallet.On("Withdraw", anyCtx, testUserID, "RUB", decEq("30")).Return(tt.svcRet, tt.svcErr).Once()

			w := e.do(http.MethodPost, "/api/v1/wallet/withdraw", okBody, bearer(validToken))

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestWalletRoutes_RequireAuth(t *testing.T) {
	routes := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/balance"},
		{http.MethodPost, "/api/v1/wallet/deposit"},
		{http.MethodPost, "/api/v1/wallet/withdraw"},
		{http.MethodGet, "/api/v1/exchange/rates"},
		{http.MethodPost, "/api/v1/exchange"},
	}

	for _, r := range routes {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			e := newTestEnv(t) // ни одного On у wallet/exchange: вызов сервиса уронит тест

			w := e.do(r.method, r.path, `{}`, "")

			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}
