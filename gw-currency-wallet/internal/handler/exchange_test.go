package handler

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/stretchr/testify/assert"
)

func TestGetRates(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		e := newTestEnv(t)
		e.exchange.On("GetRates", anyCtx).Return(balances{"USD": dec("1"), "RUB": dec("90.5"), "EUR": dec("0.92")}, nil).Once()

		w := e.do(http.MethodGet, "/api/v1/exchange/rates", "", bearer(validToken))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{"rates":{"USD":1,"RUB":90.5,"EUR":0.92}}`, w.Body.String())
	})

	t.Run("exchanger down", func(t *testing.T) {
		e := newTestEnv(t)
		e.exchange.On("GetRates", anyCtx).Return(nil, fmt.Errorf("%w: timeout", service.ErrRatesUnavailable)).Once()

		w := e.do(http.MethodGet, "/api/v1/exchange/rates", "", bearer(validToken))

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestExchange(t *testing.T) {
	const okBody = `{"from_currency":"USD","to_currency":"EUR","amount":100}`

	t.Run("ok", func(t *testing.T) {
		e := newTestEnv(t)
		res := service.ExchangeResult{
			ExchangedAmount: dec("92"),
			// сервис отдаёт все три кошелька — в ответ должны попасть только два участвующих
			NewBalance: balances{"USD": dec("0"), "EUR": dec("92"), "RUB": dec("500")},
		}
		e.exchange.On("Exchange", anyCtx, testUserID, "USD", "EUR", decEq("100")).Return(res, nil).Once()

		w := e.do(http.MethodPost, "/api/v1/exchange", okBody, bearer(validToken))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{
			"message": "Exchange successful",
			"exchanged_amount": 92,
			"new_balance": {"USD": 0, "EUR": 92}
		}`, w.Body.String())
	})

	errCases := []struct {
		name       string
		svcErr     error
		wantStatus int
	}{
		{"insufficient funds", service.ErrInsufficientFunds, http.StatusBadRequest},
		{"invalid amount", service.ErrInvalidAmount, http.StatusBadRequest},
		{"invalid currency", service.ErrInvalidCurrency, http.StatusBadRequest},
		{"rates unavailable", service.ErrRatesUnavailable, http.StatusServiceUnavailable},
		{"internal error", errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tt := range errCases {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv(t)
			e.exchange.On("Exchange", anyCtx, testUserID, "USD", "EUR", decEq("100")).
				Return(service.ExchangeResult{}, tt.svcErr).Once()

			w := e.do(http.MethodPost, "/api/v1/exchange", okBody, bearer(validToken))

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}

	t.Run("missing to_currency", func(t *testing.T) {
		e := newTestEnv(t)

		w := e.do(http.MethodPost, "/api/v1/exchange", `{"from_currency":"USD","amount":1}`, bearer(validToken))

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
