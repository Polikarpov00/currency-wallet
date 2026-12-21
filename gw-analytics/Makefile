CH_URL ?= clickhouse://localhost:9000?username=analytics&password=analytics&database=analytics

.PHONY: run build test migrate-up migrate-down migrate-force docker-build

run:
	go run ./cmd -c config.env

build:
	go build -o bin/gw-analytics ./cmd

test:
	go test -race -count=1 ./...

migrate-up:
	migrate -path migrations -database "$(CH_URL)" up

migrate-down:
	migrate -path migrations -database "$(CH_URL)" down 1

migrate-force:
	migrate -path migrations -database "$(CH_URL)" force $(V)

docker-build:
	docker build -f Dockerfile -t gw-analytics ..