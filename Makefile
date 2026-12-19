.PHONY: up down build run test tidy

up:
	docker compose up -d

down:
	docker compose down

build:
	go build -o bin/evm-sec-indexer ./cmd/indexer

run:
	go run ./cmd/indexer --config configs/chains.yaml --role all

test:
	go test -v -race ./...

tidy:
	go mod tidy
