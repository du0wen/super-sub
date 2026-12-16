.PHONY: build test test-race vet run-stateless run-full tidy

BINARY := bin/super-sub
VERSION ?= 0.1.0-dev
LDFLAGS := -s -w -X super-sub/internal/server/handler.Version=$(VERSION)

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/super-sub

vet:
	go vet ./...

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
