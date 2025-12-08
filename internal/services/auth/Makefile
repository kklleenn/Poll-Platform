.PHONY: help build run test lint docker-build docker-run migrate-up migrate-down clean

APP_NAME=auth-service
DOCKER_IMAGE=poll-platform/$(APP_NAME)
DOCKER_TAG=latest
MAIN_PATH=./cmd/app/main.go
MIGRATIONS_PATH=./migrations

help:
	@echo "Available commands:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make test           - Run tests with coverage"
	@echo "  make test-unit      - Run unit tests only"
	@echo "  make lint           - Run linter"
	@echo "  make fmt            - Format code"
	@echo "  make deps           - Install dependencies"
	@echo "  make docker-build   - Build Docker image"
	@echo "  make docker-run     - Run in Docker"
	@echo "  make migrate-up     - Apply migrations"
	@echo "  make migrate-down   - Rollback migrations"
	@echo "  make clean          - Clean generated files"

build:
	@echo "Building $(APP_NAME)..."
	@go build -o bin/$(APP_NAME) $(MAIN_PATH)
	@echo "Build complete: bin/$(APP_NAME)"

run:
	@echo "Running $(APP_NAME)..."
	@go run $(MAIN_PATH)

test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-integration:
	@echo "Running integration tests..."
	@go test -v -count=1 -timeout=5m ./test/integration/...

test-integration-short:
	@echo "Running short integration tests..."
	@go test -v -count=1 -timeout=2m -short ./test/integration/...

test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-all: test test-integration
	@echo "All tests completed!"

test-unit:
	@echo "Running unit tests..."
	@go test -v -short ./...

bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

lint:
	@echo "Running linter..."
	@golangci-lint run ./...

fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@goimports -w .

vet:
	@echo "Running go vet..."
	@go vet ./...

deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

deps-update:
	@echo "Updating dependencies..."
	@go get -u ./...
	@go mod tidy

docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) -f Dockerfile ../..
	@echo "Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

docker-run:
	@echo "Running in Docker..."
	@docker run --rm --name $(APP_NAME) -p 50051:50051 --env-file .env $(DOCKER_IMAGE):$(DOCKER_TAG)

docker-stop:
	@docker stop $(APP_NAME) || true

migrate-install:
	@echo "Installing migrate tool..."
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate-up:
	@echo "Applying migrations..."
	@migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" up
	@echo "Migrations applied"

migrate-down:
	@echo "Rolling back migrations..."
	@migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" down
	@echo "Migrations rolled back"

migrate-create:
	@echo "Creating migration: $(NAME)"
	@migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(NAME)

migrate-force:
	@echo "Forcing migration version to $(VERSION)"
	@migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" force $(VERSION)

gen-mocks:
	@echo "Generating mocks..."
	@mockgen -source=internal/usecase/interface.go -destination=internal/usecase/mocks/mock_repository.go -package=mocks

clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@go clean -cache -testcache -modcache
	@echo "Cleaned"

ci: deps lint test
	@echo "CI pipeline completed"

tools:
	@echo "Installing tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install github.com/golang/mock/mockgen@latest
	@echo "Tools installed"

.DEFAULT_GOAL := help
