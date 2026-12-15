package storages

import (
	"context"
	"errors"
)

var (
	ErrUserExists   = errors.New("user exists")
	ErrUserNotFound = errors.New("user not found")
)

type Storage interface {
	CreateUser(ctx context.Context, u User) (int64, error)
	GetUserByUsername(ctx context.Context, username string) (User, error)
	Close()
}
