
SHELL := /usr/bin/env bash
LOAD_ENV := set -a; if [ -f .env ]; then source .env; fi; set +a

.DEFAULT_GOAL := help

.PHONY: help install dev dev-server dev-client test test-server test-client bench build

help: ## List all available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
	awk 'BEGIN {FS = ":.*?## "}; {printf "  make %-16s %s\n", $$1, $$2}'

install: ## Install server and client dependencies
	cd server && go mod tidy
	pnpm --dir client install

dev: ## Start client and server concurrently
	@$(MAKE) -j2 dev-server dev-client

dev-server: ## Start Go development server
	@$(LOAD_ENV); cd server && go run ./cmd/server

dev-client: ## Start frontend development server
	@$(LOAD_ENV); pnpm --dir client dev

test: ## Run all client and server tests
	@$(MAKE) test-client && $(MAKE) test-server

test-client: ## Run client typecheck and tests
	pnpm --dir client typecheck
	pnpm --dir client test --passWithNoTests

test-server: ## Run Go tests with race detection
	cd server && go test -race -v ./...

bench: ## Run Go benchmarks
	cd server && go test -run=^$$ -bench=. -benchmem ./...

build: ## Build optimized server and client
	cd server && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/tideweave ./cmd/server
	pnpm --dir client build
