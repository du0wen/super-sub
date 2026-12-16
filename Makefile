.PHONY: build test test-race run-stateless run-full tidy

BINARY := bin/super-sub

build:
	go build -o $(BINARY) ./cmd/super-sub

test:
	go test -v ./...

test-race:
	go test -race -v ./...

run-stateless:
	go run ./cmd/super-sub -mode stateless -web-dir web

run-full:
	go run ./cmd/super-sub -mode full -web-dir web

tidy:
	go mod tidy
