package handler

import (
	"errors"
	"net/http"
	"testing"

	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/stretchr/testify/assert"
)

func TestRegister(t *testing.T) {
	const okBody = `{"username":"bob","password":"secret123","email":"bob@example.com"}`

	tests := []struct {
		name       string
		body       string
		serviceErr error
		callsSvc   bool // false — запрос должен отсечься до сервиса
		wantStatus int
		wantKey    string
	}{
		{"ok", okBody, nil, true, http.StatusCreated, "message"},
		{"user exists", okBody, service.ErrUserExists, true, http.StatusBadRequest, "error"},
		{"internal error", okBody, errors.New("db down"), true, http.StatusInternalServerError, "error"},
		{"broken json", `{"username":`, nil, false, http.StatusBadRequest, "error"},
		{"short password", `{"username":"bob","password":"123","email":"bob@example.com"}`, nil, false, http.StatusBadRequest, "error"},
		{"bad email", `{"username":"bob","password":"secret123","email":"not-email"}`, nil, false, http.StatusBadRequest, "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEnv(t)
			if tt.callsSvc {
				e.auth.On("Register", anyCtx, "bob", "bob@example.com", "secret123").Return(tt.serviceErr).Once()
			}

			w := e.do(http.MethodPost, "/api/v1/register", tt.body, "")

			assert.Equal(t, tt.wantStatus, w.Code)
			assert.Contains(t, decodeJSON(t, w), tt.wantKey)
		})
	}
}

func TestLogin(t *testing.T) {
	const okBody = `{"username":"bob","password":"secret123"}`

	t.Run("ok", func(t *testing.T) {
		e := newTestEnv(t)
		e.auth.On("Login", anyCtx, "bob", "secret123").Return("jwt-token", nil).Once()

		w := e.do(http.MethodPost, "/api/v1/login", okBody, "")

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "jwt-token", decodeJSON(t, w)["token"])
	})

	t.Run("invalid credentials", func(t *testing.T) {
		e := newTestEnv(t)
		e.auth.On("Login", anyCtx, "bob", "secret123").Return("", service.ErrInvalidCredentials).Once()

		w := e.do(http.MethodPost, "/api/v1/login", okBody, "")

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		e := newTestEnv(t)
		e.auth.On("Login", anyCtx, "bob", "secret123").Return("", errors.New("db down")).Once()

		w := e.do(http.MethodPost, "/api/v1/login", okBody, "")

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("missing password", func(t *testing.T) {
		e := newTestEnv(t)

		w := e.do(http.MethodPost, "/api/v1/login", `{"username":"bob"}`, "")

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestAuthMiddleware(t *testing.T) {
	t.Run("no header", func(t *testing.T) {
		e := newTestEnv(t)

		w := e.do(http.MethodGet, "/api/v1/balance", "", "")

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("not bearer", func(t *testing.T) {
		e := newTestEnv(t)

		w := e.do(http.MethodGet, "/api/v1/balance", "", "Basic "+validToken)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid token", func(t *testing.T) {
		e := newTestEnv(t)
		e.auth.On("ParseToken", "bad-token").Return(int64(0), service.ErrInvalidToken).Once()

		w := e.do(http.MethodGet, "/api/v1/balance", "", bearer("bad-token"))

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		e.wallet.AssertNotCalled(t, "GetBalances", anyCtx, anyCtx)
	})
}
