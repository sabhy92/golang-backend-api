GO ?= go
APP_NAME ?= gateway
CONFIG_PATH ?= ./gateway.config.json

.PHONY: fmt vet test race bench build run ci

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

bench:
	$(GO) test -run='^$$' -bench=. -benchmem ./...

build:
	mkdir -p bin
	$(GO) build -o bin/$(APP_NAME) ./cmd/gateway

run:
	CONFIG_PATH=$(CONFIG_PATH) $(GO) run ./cmd/gateway

ci: fmt vet test race
