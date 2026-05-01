.PHONY: all build test lint clean serve docker-build sdk-build sdk-test fmt help

# Default target
all: build test

# Go targets
build: ## Build the CLI and example dashboard
	@mkdir -p bin
	go build -o bin/pl ./cmd/pl/
	go build -o bin/dashboard ./examples/dashboard/

test: ## Run all Go tests
	go test ./... -v -race

test-short: ## Run Go tests without verbose output
	go test ./... -race

fmt: ## Format Go source files
	gofmt -s -w .

lint: ## Run Go linters (go vet + golangci-lint if available)
	go vet ./...
	@which golangci-lint > /dev/null 2>&1 && golangci-lint run || echo "golangci-lint not installed — skipping (install: https://golangci-lint.run/welcome/install/)"

clean: ## Clean build artifacts
	rm -rf bin/ dist/
	rm -rf sdk/typescript/dist/ sdk/typescript/node_modules/

# Server targets
serve: build ## Start the example dashboard server
	./bin/dashboard

serve-dev: ## Start the dev server using CLI
	go run ./cmd/pl/ serve --port 4200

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
