.PHONY: all build test lint clean serve docker-build sdk-build sdk-test fmt help test-cover setup-hooks setup check

# Default target
all: build test

# Version injection
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

# Go targets
build: ## Build the CLI and example dashboard
	@mkdir -p bin
	go build $(LDFLAGS) -o bin/pl ./cmd/pl/
	go build -o bin/dashboard ./examples/dashboard/

test: ## Run all Go tests
	go test ./... -v -race

test-short: ## Run Go tests without verbose output
	go test ./... -race

test-cover: ## Run Go tests with coverage report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

fmt: ## Format Go source files
	gofmt -s -w .

lint: ## Run Go linters (go vet + golangci-lint if available)
	go vet ./...
	@which golangci-lint > /dev/null 2>&1 && golangci-lint run || echo "golangci-lint not installed — skipping (install: https://golangci-lint.run/welcome/install/)"

clean: ## Clean build artifacts
	rm -rf bin/ dist/
	rm -rf sdk/typescript/dist/ sdk/typescript/node_modules/

bench: ## Run benchmarks
	go test -bench=. -benchmem ./internal/cache/... ./internal/compose/... ./internal/render/... 2>/dev/null; true

# Server targets
serve: build ## Start the example dashboard server
	./bin/dashboard

serve-dev: ## Start the dev server using CLI
	go run ./cmd/pl/ serve --port 4200

dev: ## Start dev server with auto-reload (requires air: go install github.com/air-verse/air@latest)
	@which air > /dev/null 2>&1 && air --build.cmd "go build -o bin/pl ./cmd/pl/" --build.bin "./bin/pl serve --port 4200" --build.exclude_dir "sdk,node_modules,bin,dist" || \
	(echo "air not found. Install it for hot-reload:" && echo "  go install github.com/air-verse/air@latest" && echo "" && echo "Falling back to 'make serve-dev'..." && $(MAKE) serve-dev)

# TypeScript SDK targets
sdk-install: ## Install TypeScript SDK dependencies
	cd sdk/typescript && npm install

sdk-build: sdk-install ## Build TypeScript SDK
	cd sdk/typescript && npm run build

sdk-test: sdk-install ## Run TypeScript SDK tests
	cd sdk/typescript && npm test

# Docker targets
docker-build: ## Build Docker image
	docker build -t primitivelayers .

docker-run: docker-build ## Run Docker container
	docker run -p 8080:8080 primitivelayers

docker-compose-up: ## Start with docker-compose
	docker compose up --build

# All tests
test-all: test sdk-test ## Run all tests (Go + TypeScript)

# Build all
build-all: build sdk-build ## Build everything (Go + TypeScript)

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

setup-hooks: ## Install git pre-commit hook for fmt + lint
	@mkdir -p .git/hooks
	@printf '#!/bin/sh\nset -e\nmake fmt\nmake lint\n' > .git/hooks/pre-commit
	@chmod +x .git/hooks/pre-commit
	@echo "Pre-commit hook installed (.git/hooks/pre-commit)"

setup: ## One-command project setup for new contributors
	@if [ ! -f .env ]; then cp .env.example .env && echo "Created .env from .env.example"; else echo ".env already exists — skipping copy"; fi
	$(MAKE) setup-hooks
	$(MAKE) build-all
	@echo ""
	@echo "✅ Setup complete! Next steps:"
	@echo "  make test-all    — run the full test suite"
	@echo "  make serve-dev   — start the dev server"
	@echo "  make help        — see all available targets"

check: fmt lint test-all ## Run full quality suite (fmt + lint + tests) before opening a PR
