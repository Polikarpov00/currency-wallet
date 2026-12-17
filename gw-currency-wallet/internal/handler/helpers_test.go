package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// TestMain выполняется один раз перед всеми тестами пакета.
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode) // без отладочного вывода Gin в консоль
	os.Exit(m.Run())
}

const (
	validToken = "valid-token"
	testUserID = int64(7)
)

// testEnv — роутер с моками всех трёх сервисов.
type testEnv struct {
	auth     *mockAuth
	wallet   *mockWallet
	exchange *mockExchange
	router   http.Handler
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	e := &testEnv{auth: new(mockAuth), wallet: new(mockWallet), exchange: new(mockExchange)}
	log := slog.New(slog.DiscardHandler) // логи в тестах не нужны
	e.router = New(e.auth, e.wallet, e.exchange, log).Router()

	// validToken всегда принадлежит testUserID; Maybe — не каждому тесту нужен токен.
	e.auth.On("ParseToken", validToken).Return(testUserID, nil).Maybe()

	// Cleanup выполнится после теста: проверяем, что все ожидаемые вызовы были.
	t.Cleanup(func() {
		e.auth.AssertExpectations(t)
		e.wallet.AssertExpectations(t)
		e.exchange.AssertExpectations(t)
	})
	return e
}

// bearer собирает заголовок Authorization.
func bearer(token string) string { return "Bearer " + token }

// do отправляет запрос прямо в роутер, без сети, и возвращает записанный ответ.
// authHeader — значение заголовка Authorization целиком ("" — без заголовка).
func (e *testEnv) do(method, path, body, authHeader string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

// decodeJSON разбирает тело ответа в map — удобно проверять поля.
func decodeJSON(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out), "body: %s", w.Body.String())
	return out
}

var anyCtx = mock.Anything
