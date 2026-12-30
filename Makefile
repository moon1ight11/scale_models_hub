-include .env
export

.PHONY: help run build test cover swag tidy fmt vet lint

BIN_DIR := bin
BIN     := $(BIN_DIR)/api
MAIN    := ./cmd

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

run:
	go run $(MAIN)

build:
	@mkdir -p $(BIN_DIR)
	go build -ldflags="-s -w" -o $(BIN) $(MAIN)

test:
	go test ./... -race

cover:
	go test ./... -race -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "coverage.html"

swag:
	swag init -g cmd/main.go -o docs --parseDependency --parseInternal

tidy:
	go mod tidy

fmt:
	gofmt -w .

vet:
	go vet ./...

lint: vet