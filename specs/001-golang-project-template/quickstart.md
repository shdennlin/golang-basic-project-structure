# Quick Start Guide: Modern Golang Project Template

**Feature**: Modern Golang Project Template
**Phase**: 1 (Design & Contracts)
**Date**: 2025-10-29

## Overview

This guide helps you get started with the Modern Golang Project Template quickly. Within 5 minutes, you'll have a running application with all services (API, database, storage, observability) containerized and ready for development.

**Technology Stack**: This template uses Chi router (lightweight, idiomatic Go), Zerolog (zero-allocation logging), gRPC, GraphQL, GORM, and modern observability tools (Prometheus, OpenTelemetry).

## Prerequisites

### Required Software

- **Go**: Version 1.25.3+ ([Download](https://golang.org/dl/))
- **Docker**: Version 24+ ([Download](https://www.docker.com/products/docker-desktop))
- **Docker Compose**: Version 2.0+ (included with Docker Desktop)
- **Make**: For build automation (pre-installed on macOS/Linux, [Windows instructions](https://gnuwin32.sourceforge.net/packages/make.htm))
- **Git**: For version control

### Verify Installation

```bash
# Check Go version
go version  # Should show 1.25.3 or higher

# Check Docker
docker --version  # Should show 24.0 or higher
docker compose version  # Should show 2.0 or higher

# Check Make
make --version
```

## Quick Start (5 Minutes)

### 1. Clone and Setup (1 minute)

```bash
# Clone the repository
git clone https://github.com/yourusername/golang-basic-project-structure.git
cd golang-basic-project-structure

# Install Go dependencies
go mod download

# Verify setup
make help  # Shows all available commands
```

### 2. Start All Services (2 minutes)

```bash
# Start all services (PostgreSQL, MongoDB, MinIO, Redis, API)
docker compose up -d

# Wait for services to be healthy (takes ~30 seconds)
docker compose ps  # Check all services are "healthy"

# View logs
docker compose logs -f api  # Follow API logs
```

**What's Running**:
- API Server: http://localhost:8080 (REST), :9090 (gRPC), :8081 (GraphQL)
- PostgreSQL: localhost:5432 (user: `postgres`, password: `postgres`, db: `taskdb`)
- MongoDB: localhost:27017 (no auth in development)
- MinIO: http://localhost:9000 (console: http://localhost:9001, credentials: `minioadmin`/`minioadmin`)
- Redis: localhost:6379

### 3. Verify API is Running (30 seconds)

```bash
# Health check
curl http://localhost:8080/api/v1/health
# Expected: {"status":"healthy","timestamp":"..."}

# Readiness check
curl http://localhost:8080/api/v1/ready
# Expected: {"status":"ready","checks":{"database":"ok","storage":"ok"}}

# Metrics endpoint
curl http://localhost:8080/metrics
# Expected: Prometheus-formatted metrics
```

### 4. Try the API (90 seconds)

#### REST API Examples

```bash
# Register a new user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo@example.com",
    "name": "Demo User",
    "password": "SecurePass123!"
  }'
# Save the token from response

# Set token for subsequent requests
export TOKEN="<your-jwt-token>"

# Create a task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Task",
    "description": "This is a test task",
    "priority": "HIGH"
  }'

# List tasks
curl http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer $TOKEN"

# Get current user
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN"
```

#### gRPC Examples (using grpcurl)

```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List services
grpcurl -plaintext localhost:9090 list

# Call health check
grpcurl -plaintext localhost:9090 task.v1.HealthService/Check

# Create task (requires JWT token in metadata)
grpcurl -plaintext \
  -H "authorization: Bearer $TOKEN" \
  -d '{"title":"gRPC Task","priority":2}' \
  localhost:9090 task.v1.TaskService/CreateTask
```

#### GraphQL Examples

```bash
# Query using curl
curl -X POST http://localhost:8081/graphql \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query { me { id name email tasks { tasks { id title status } total } } }"
  }'

# Or open GraphQL Playground
open http://localhost:8081/playground
```

## Development Workflow

### Running Locally (Without Docker)

```bash
# Copy environment template
cp .env.example .env

# Edit .env with your local settings
# DB_HOST=localhost, STORAGE_TYPE=local, etc.

# Run database migrations
make migrate-up

# Start API server
make run

# In another terminal, run tests
make test

# Run linter
make lint
```

### Using Make Commands

```bash
# Development
make run          # Run API server locally
make run-watch    # Run with hot reload (requires air)
make test         # Run all tests
make test-unit    # Run unit tests only
make test-integration  # Run integration tests
make test-coverage     # Generate coverage report

# Code Quality
make lint         # Run golangci-lint
make fmt          # Format code
make vet          # Run go vet

# Database
make migrate-up   # Apply migrations
make migrate-down # Rollback migrations
make db-seed      # Seed test data

# Docker
make docker-build # Build Docker image
make docker-run   # Run in Docker

# Code Generation
make generate     # Generate proto, GraphQL, mocks
make proto        # Generate gRPC code from .proto
make graphql      # Generate GraphQL resolvers
make mocks        # Generate test mocks
```

### Project Structure Navigation

```
golang-basic-project-structure/
├── cmd/                    # Application entrypoints
│   └── api/main.go        # Start here to understand initialization
│
├── internal/              # Core application code
│   ├── domain/            # Business entities (start here to understand domain)
│   ├── application/       # Use cases and business logic
│   ├── adapter/           # API handlers and repositories
│   └── infrastructure/    # Framework setup and DI
│
├── pkg/                   # Reusable utilities
│   ├── logger/            # Logging configuration
│   ├── errors/            # Error handling
│   └── middleware/        # HTTP middleware
│
├── api/                   # API contracts
│   ├── proto/             # gRPC definitions
│   ├── graphql/           # GraphQL schemas
│   └── openapi/           # REST API specs
│
├── tests/                 # Test files
│   ├── integration/       # Integration tests
│   └── e2e/               # End-to-end tests
│
├── docs/                  # Documentation
│   ├── architecture.md    # Architecture overview
│   └── api-*.md           # API documentation
│
└── config/                # Configuration files
```

## Common Development Tasks

### Adding a New API Endpoint

#### 1. Define Domain Model (if needed)

```go
// internal/domain/model/your_entity.go
package model

type YourEntity struct {
    ID        UUID
    Name      string
    CreatedAt time.Time
}
```

#### 2. Define Repository Interface

```go
// internal/domain/repository/your_repository.go
package repository

type YourRepository interface {
    Create(ctx context.Context, entity *model.YourEntity) error
    FindByID(ctx context.Context, id UUID) (*model.YourEntity, error)
}
```

#### 3. Implement Repository

```go
// internal/adapter/repository/postgres/your_repository.go
package postgres

type yourRepository struct {
    db *gorm.DB
}

func (r *yourRepository) Create(ctx context.Context, entity *model.YourEntity) error {
    return r.db.WithContext(ctx).Create(entity).Error
}
```

#### 4. Create Application Service

```go
// internal/application/service/your_service.go
package service

type YourService struct {
    repo repository.YourRepository
}

func (s *YourService) CreateEntity(ctx context.Context, name string) (*model.YourEntity, error) {
    entity := &model.YourEntity{
        ID:   uuid.New(),
        Name: name,
    }
    return entity, s.repo.Create(ctx, entity)
}
```

#### 5. Add REST Handler

```go
// internal/adapter/api/rest/handler/your_handler.go
package handler

func (h *YourHandler) Create(c *gin.Context) {
    var req CreateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    entity, err := h.service.CreateEntity(c.Request.Context(), req.Name)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(201, entity)
}
```

#### 6. Register Route

```go
// internal/adapter/api/rest/router.go
v1.POST("/your-entities", yourHandler.Create)
```

#### 7. Write Tests

```go
// internal/adapter/api/rest/handler/your_handler_test.go
func TestYourHandler_Create(t *testing.T) {
    // Test implementation
}
```

### Running Different API Interfaces

#### REST Only

```bash
# In .env or config.yaml
API_REST_ENABLED=true
API_GRPC_ENABLED=false
API_GRAPHQL_ENABLED=false

make run
```

#### gRPC Only

```bash
API_REST_ENABLED=false
API_GRPC_ENABLED=true
API_GRAPHQL_ENABLED=false

make run
```

#### All Interfaces

```bash
API_REST_ENABLED=true
API_GRPC_ENABLED=true
API_GRAPHQL_ENABLED=true
API_WEBSOCKET_ENABLED=true

make run
```

### Switching Databases

#### Use PostgreSQL (Default)

```yaml
# config/config.yaml
database:
  type: postgres
  postgres:
    host: localhost
    port: 5432
    user: postgres
    password: postgres
    database: taskdb
```

#### Use MongoDB

```yaml
database:
  type: mongodb
  mongodb:
    uri: mongodb://localhost:27017
    database: taskdb
```

### Switching Storage

#### Use MinIO (Default)

```yaml
storage:
  type: minio
  minio:
    endpoint: localhost:9000
    accessKey: minioadmin
    secretKey: minioadmin
    bucket: tasks
    useSSL: false
```

#### Use Local Filesystem

```yaml
storage:
  type: local
  local:
    basePath: ./uploads
```

## Testing

### Run All Tests

```bash
# Run all tests with coverage
make test-coverage

# View coverage report
open coverage.html
```

### Run Specific Test Suites

```bash
# Unit tests only (fast, no external dependencies)
make test-unit

# Integration tests (requires Docker)
make test-integration

# E2E tests (tests complete user journeys)
make test-e2e

# Run specific package tests
go test ./internal/domain/model/... -v

# Run with race detection
go test -race ./...
```

### Writing Tests

#### Unit Test Example

```go
// internal/application/service/task_service_test.go
func TestTaskService_CreateTask(t *testing.T) {
    // Setup
    mockRepo := mocks.NewMockTaskRepository(t)
    service := NewTaskService(mockRepo)

    // Mock expectations
    mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

    // Execute
    task, err := service.CreateTask(context.Background(), "Test Task")

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, task)
    assert.Equal(t, "Test Task", task.Title)
}
```

#### Integration Test Example

```go
// tests/integration/task_repository_test.go
func TestTaskRepository_Integration(t *testing.T) {
    // Start PostgreSQL test container
    ctx := context.Background()
    container, db := setupTestDatabase(t, ctx)
    defer container.Terminate(ctx)

    // Run test against real database
    repo := postgres.NewTaskRepository(db)
    task := &model.Task{Title: "Integration Test"}

    err := repo.Create(ctx, task)
    assert.NoError(t, err)

    found, err := repo.FindByID(ctx, task.ID)
    assert.NoError(t, err)
    assert.Equal(t, task.Title, found.Title)
}
```

## Debugging

### View Logs

```bash
# Follow all container logs
docker compose logs -f

# Follow API logs only
docker compose logs -f api

# View database logs
docker compose logs postgres

# View MinIO logs
docker compose logs minio
```

### Debug API Server

```bash
# Run with debug logging
LOG_LEVEL=debug make run

# Or set in config
# config/config.dev.yaml
log:
  level: debug
  format: console  # Prettier console output for development
```

### Connect to Databases

```bash
# PostgreSQL
docker compose exec postgres psql -U postgres -d taskdb

# MongoDB
docker compose exec mongodb mongosh

# Redis
docker compose exec redis redis-cli
```

### Profile Performance

```bash
# CPU profiling
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof

# Memory profiling
go test -memprofile=mem.prof -bench=.
go tool pprof mem.prof

# Or access profiling endpoints (when enabled)
go tool pprof http://localhost:8080/debug/pprof/profile
```

## Deployment

### Build Production Image

```bash
# Build optimized Docker image
make docker-build

# Tag for registry
docker tag golang-basic-project-structure:latest your-registry/app:v1.0.0

# Push to registry
docker push your-registry/app:v1.0.0
```

### Deploy to Kubernetes

```bash
# Apply Kubernetes manifests
kubectl apply -f deployments/kubernetes/

# Check deployment status
kubectl get pods
kubectl get services

# View logs
kubectl logs -f deployment/task-api

# Port forward for local testing
kubectl port-forward service/task-api 8080:8080
```

## Troubleshooting

### Docker Compose Not Starting

```bash
# Check for port conflicts
lsof -i :8080  # Check if port 8080 is in use

# Clean up and restart
docker compose down -v  # Remove volumes
docker compose up -d
```

### Database Connection Errors

```bash
# Verify database is healthy
docker compose ps postgres
docker compose logs postgres

# Reconnect
docker compose restart api
```

### Module Download Failures

```bash
# Clear module cache
go clean -modcache

# Re-download
go mod download
go mod tidy
```

## Next Steps

1. **Read Architecture Documentation**: `docs/architecture.md`
2. **Explore API Documentation**:
   - REST: http://localhost:8080/swagger/
   - GraphQL: http://localhost:8081/playground
   - gRPC: See `api/proto/*.proto`
3. **Check Development Guide**: `docs/development.md`
4. **Review Test Examples**: `tests/` directory
5. **Customize Configuration**: `config/` directory

## Additional Resources

- **Go Documentation**: https://golang.org/doc/
- **Gin Framework**: https://gin-gonic.com/
- **GORM**: https://gorm.io/
- **gRPC Go**: https://grpc.io/docs/languages/go/
- **gqlgen**: https://gqlgen.com/
- **Docker Compose**: https://docs.docker.com/compose/
- **Kubernetes**: https://kubernetes.io/docs/

## Getting Help

- **Issues**: Report bugs or request features on GitHub Issues
- **Discussions**: Ask questions in GitHub Discussions
- **Documentation**: Check `docs/` directory for detailed guides

---

**Congratulations!** You now have a fully functional Go project template with multiple API interfaces, database abstraction, containerization, and observability. Start building your features on this solid foundation!
