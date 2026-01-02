.PHONY: build run test clean migrate-up migrate-down docker-up docker-down

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod
BINARY_NAME=ledger-server

# Build the application
build:
	$(GOBUILD) -o bin/$(BINARY_NAME) ./cmd/server

# Run the application
run:
	$(GORUN) ./cmd/server

# Run tests
test:
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Run database migrations (requires golang-migrate)
migrate-up:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ledger?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/ledger?sslmode=disable" down

# Docker commands
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-build:
	docker build -t double-entry-ledger .

# Development helpers
dev: docker-up migrate-up run

# Lint (requires golangci-lint)
lint:
	golangci-lint run

# Format code
fmt:
	$(GOCMD) fmt ./...
