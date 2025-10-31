.PHONY: help build test lint fmt run migrate-up migrate-down generate docker-build proto graphql mocks clean

# Variables
BINARY_NAME=api
MAIN_PATH=./cmd/api
BUILD_DIR=./bin
DOCKER_IMAGE=golang-basic-project-structure
VERSION?=latest

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOVET=$(GOCMD) vet

help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

## Development

run: ## Run the application locally
	$(GOCMD) run $(MAIN_PATH)/main.go

run-watch: ## Run with hot reload (requires air: go install github.com/cosmtrek/air@latest)
	air

build: ## Build the application
	@echo "Building $(BINARY_NAME)..."
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) -v $(MAIN_PATH)

clean: ## Remove build artifacts
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -rf tmp/
	@rm -f coverage.txt coverage.html

## Testing

test: ## Run all tests
	$(GOTEST) -v -race -coverprofile=coverage.txt -covermode=atomic ./...

test-unit: ## Run unit tests only
	$(GOTEST) -v -short ./...

test-integration: ## Run integration tests
	$(GOTEST) -v -run Integration ./tests/integration/...

test-e2e: ## Run end-to-end tests
	$(GOTEST) -v -run E2E ./tests/e2e/...

test-coverage: test ## Run tests and generate coverage report
	$(GOCMD) tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

## Code Quality

lint: ## Run linters
	golangci-lint run ./...

fmt: ## Format code
	$(GOFMT) -s -w .
	go mod tidy

vet: ## Run go vet
	$(GOVET) ./...

## Database

migrate-up: ## Apply database migrations
	@echo "Running migrations..."
	migrate -path migrations/postgres -database "postgresql://postgres:postgres@localhost:5432/taskdb?sslmode=disable" up

migrate-down: ## Rollback database migrations
	@echo "Rolling back migrations..."
	migrate -path migrations/postgres -database "postgresql://postgres:postgres@localhost:5432/taskdb?sslmode=disable" down 1

migrate-create: ## Create a new migration (usage: make migrate-create NAME=create_users_table)
	@echo "Creating migration: $(NAME)"
	migrate create -ext sql -dir migrations/postgres -seq $(NAME)

# Seeding uses shell script + HTTP API approach instead of direct DB access
# This validates the entire stack: auth → business logic → repository → database
# and works database-agnostically through the API layer
db-seed: ## Seed database with test data (PostgreSQL)
	@./scripts/seed.sh postgres

db-seed-mongodb: ## Seed database with test data (MongoDB)
	@./scripts/seed.sh mongodb

db-seed-sqlite: ## Seed database with test data (SQLite)
	@./scripts/seed.sh sqlite

db-seed-clean: ## Clean and seed database with test data (PostgreSQL)
	@./scripts/seed.sh postgres --clean

## Code Generation

generate: proto graphql mocks ## Run all code generation

proto: ## Generate gRPC code from proto files
	@echo "Generating gRPC code..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/task/v1/*.proto

graphql: ## Generate GraphQL resolvers
	@echo "Generating GraphQL code..."
	cd api/graphql && go run github.com/99designs/gqlgen generate

mocks: ## Generate test mocks
	@echo "Generating mocks..."
	mockgen -source=internal/domain/repository/user_repository.go -destination=tests/mocks/mock_user_repository.go -package=mocks
	mockgen -source=internal/domain/repository/task_repository.go -destination=tests/mocks/mock_task_repository.go -package=mocks
	mockgen -source=internal/domain/repository/attachment_repository.go -destination=tests/mocks/mock_attachment_repository.go -package=mocks
	mockgen -source=internal/domain/repository/file_storage.go -destination=tests/mocks/mock_file_storage.go -package=mocks

## Docker

docker-build: ## Build Docker image
	docker build -t $(DOCKER_IMAGE):$(VERSION) -f deployments/docker/Dockerfile .

docker-run: ## Run Docker container
	docker run -p 8080:8080 -p 9090:9090 --env-file .env $(DOCKER_IMAGE):$(VERSION)

docker-compose-up: ## Start all services with docker-compose
	docker compose up -d

docker-compose-down: ## Stop all services
	docker compose down -v

docker-compose-logs: ## View docker-compose logs
	docker compose logs -f

## Dependencies

deps: ## Download dependencies
	$(GOMOD) download
	$(GOMOD) tidy

deps-upgrade: ## Upgrade dependencies
	$(GOGET) -u ./...
	$(GOMOD) tidy

## Installation

install-tools: ## Install required development tools
	@echo "Installing tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/golang/mock/mockgen@latest
	go install github.com/99designs/gqlgen@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest

## Deployment

k8s-apply: ## Apply Kubernetes manifests
	kubectl apply -f deployments/kubernetes/

k8s-delete: ## Delete Kubernetes resources
	kubectl delete -f deployments/kubernetes/

k8s-logs: ## View Kubernetes logs
	kubectl logs -f deployment/task-api

## Utilities

version: ## Show version
	@echo "Version: $(VERSION)"

check: lint vet test ## Run all checks (lint, vet, test)

all: clean deps generate build test ## Run full build pipeline
