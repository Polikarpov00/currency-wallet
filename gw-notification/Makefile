.PHONY: run build test docker-build

run:
	go run ./cmd -c config.env

build:
	go build -o bin/gw-notification ./cmd

test:
	go test -race -count=1 ./...

docker-build:
	docker build -f Dockerfile -t gw-notification ..