.PHONY: run build test

run:
	go run ./cmd -c config.env

build:
	go build -o bin/gw-notification ./cmd

test:
	go test -race -count=1 ./...