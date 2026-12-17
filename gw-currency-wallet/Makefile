DB_URL ?= postgres://postgres:postgres@localhost:5432/wallet?sslmode=disable

.PHONY: run build migrate-up migrate-down migrate-force test cover swag docker-build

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

test:
	go test -race -count=1 ./...

cover:
	go test -count=1 -coverprofile=coverage.out ./internal/...
	go tool cover -func=coverage.out | tail -1

swag:
	swag fmt
	swag init -g cmd/main.go -o docs

docker-build:
	docker build -f Dockerfile -t gw-currency-wallet ..