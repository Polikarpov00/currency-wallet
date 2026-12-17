package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Polikarpov00/gw-currency-wallet/internal/storages"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

const testSecret = "test-secret"

func TestRegister_HashesPassword(t *testing.T) {
	st := new(mockStorage)
	svc := NewAuthService(st, testSecret, time.Hour)

	// MatchedBy: проверяем, что в хранилище ушёл не пароль, а bcrypt-хеш от него.
	st.On("CreateUser", mock.Anything, mock.MatchedBy(func(u storages.User) bool {
		return u.Username == "bob" &&
			u.Email == "bob@example.com" &&
			u.PasswordHash != "secret123" &&
			bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("secret123")) == nil
	})).Return(int64(1), nil).Once()

	err := svc.Register(context.Background(), "bob", "bob@example.com", "secret123")

	require.NoError(t, err)
	st.AssertExpectations(t)
}

func TestRegister_Errors(t *testing.T) {
	dbErr := errors.New("connection refused")

	tests := []struct {
		name       string
		storageErr error
		wantErr    error
	}{
		{"user exists", storages.ErrUserExists, ErrUserExists},
		{"db failure", dbErr, dbErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := new(mockStorage)
			st.On("CreateUser", mock.Anything, mock.Anything).Return(int64(0), tt.storageErr).Once()
			svc := NewAuthService(st, testSecret, time.Hour)

			err := svc.Register(context.Background(), "bob", "bob@example.com", "secret123")

			assert.ErrorIs(t, err, tt.wantErr)
			st.AssertExpectations(t)
		})
	}
}

// userWithPassword — пользователь из «БД» с настоящим bcrypt-хешем.
// MinCost вместо DefaultCost — чтобы тесты не тормозили (bcrypt специально медленный).
func userWithPassword(t *testing.T, id int64, password string) storages.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	return storages.User{ID: id, Username: "bob", PasswordHash: string(hash)}
}

func TestLogin_Success(t *testing.T) {
	st := new(mockStorage)
	st.On("GetUserByUsername", mock.Anything, "bob").Return(userWithPassword(t, 42, "secret123"), nil).Once()
	svc := NewAuthService(st, testSecret, time.Hour)

	token, err := svc.Login(context.Background(), "bob", "secret123")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	// Круговая проверка: что выдали — то и должны уметь разобрать.
	userID, err := svc.ParseToken(token)
	require.NoError(t, err)
	assert.Equal(t, int64(42), userID)
	st.AssertExpectations(t)
}

func TestLogin_Errors(t *testing.T) {
	dbErr := errors.New("connection refused")

	tests := []struct {
		name     string
		user     storages.User
		dbErr    error
		password string
		wantErr  error
	}{
		{"unknown user", storages.User{}, storages.ErrUserNotFound, "secret123", ErrInvalidCredentials},
		{"wrong password", userWithPassword(t, 42, "secret123"), nil, "wrong-pass", ErrInvalidCredentials},
		{"db failure", storages.User{}, dbErr, "secret123", dbErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := new(mockStorage)
			st.On("GetUserByUsername", mock.Anything, "bob").Return(tt.user, tt.dbErr).Once()
			svc := NewAuthService(st, testSecret, time.Hour)

			token, err := svc.Login(context.Background(), "bob", tt.password)

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Empty(t, token)
			st.AssertExpectations(t)
		})
	}
}

// signToken подписывает произвольные claims — чтобы подделывать «плохие» токены.
func signToken(t *testing.T, method jwt.SigningMethod, key any, claims jwt.Claims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)
	return s
}

func TestParseToken_Invalid(t *testing.T) {
	svc := NewAuthService(nil, testSecret, time.Hour) // хранилище ParseToken не нужно
	now := time.Now()
	valid := jwt.RegisteredClaims{Subject: "42", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}

	tests := []struct {
		name  string
		token string
	}{
		{"garbage", "not-a-jwt"},
		{"wrong secret", signToken(t, jwt.SigningMethodHS256, []byte("other-secret"), valid)},
		{"expired", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), jwt.RegisteredClaims{
			Subject: "42", ExpiresAt: jwt.NewNumericDate(now.Add(-time.Minute)),
		})},
		{"no exp", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), jwt.RegisteredClaims{Subject: "42"})},
		{"alg none", signToken(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid)},
		{"bad subject", signToken(t, jwt.SigningMethodHS256, []byte(testSecret), jwt.RegisteredClaims{
			Subject: "abc", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.ParseToken(tt.token)
			assert.ErrorIs(t, err, ErrInvalidToken)
		})
	}
}
