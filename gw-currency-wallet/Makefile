DB_URL ?= postgres://postgres:postgres@localhost:5432/wallet?sslmode=disable

.PHONY: run build migrate-up migrate-down

run:
	go run ./cmd -c config.env

build:
	go build -o bin/gw-currency-wallet ./cmd

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-force:
	migrate -path migrations -database "$(DB_URL)" force $(V)