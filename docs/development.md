# Development Guide

## Overview

This guide provides comprehensive information for developers working on the golang-basic-project-structure template project. It covers setup, development workflows, coding standards, testing strategies, and contribution guidelines.

---

## Table of Contents

- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Project Architecture](#project-architecture)
- [Development Workflow](#development-workflow)
- [Coding Standards](#coding-standards)
- [Testing](#testing)
- [Code Generation](#code-generation)
- [Database Development](#database-development)
- [Debugging](#debugging)
- [Common Tasks](#common-tasks)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)

---

## Prerequisites

### Required Tools

| Tool | Minimum Version | Purpose |
|------|-----------------|---------|
| **Go** | 1.25.3+ | Programming language |
| **Docker** | 24.0+ | Containerization |
| **Docker Compose** | v2.0+ | Multi-container orchestration |
| **Make** | 3.81+ | Build automation |
| **Git** | 2.30+ | Version control |

### Optional Tools

| Tool | Purpose |
|------|---------|
| **golangci-lint** | Code linting |
| **grpcurl** | gRPC API testing |
| **Air** | Hot reload for development |
| **Delve** | Go debugger |
| **gomock** | Mock generation |
| **protoc** | Protocol Buffer compiler |

### Installation Commands

**macOS** (via Homebrew):
```bash
# Core tools
brew install go docker docker-compose make git

# Optional tools
brew install golangci-lint grpcurl air delve
```

**Linux** (Ubuntu/Debian):
```bash
# Core tools
sudo apt update
sudo apt install -y golang docker.io docker-compose make git

# Optional tools
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
go install github.com/cosmtrek/air@latest
go install github.com/go-delve/delve/cmd/dlv@latest
```

**Windows** (via Chocolatey):
```bash
choco install golang docker-desktop make git
```

---

## Getting Started

### Initial Setup

#### 1. Clone the Repository

```bash
git clone https://github.com/shdennlin/golang-basic-project-structure.git
cd golang-basic-project-structure
```

#### 2. Install Go Dependencies

```bash
go mod download
go mod verify
```

#### 3. Start Development Environment

```bash
# Start all services (PostgreSQL, MongoDB, MinIO, Redis, API)
docker compose up -d

# Verify services are healthy
docker compose ps

# View API logs
docker compose logs -f api-dev
```

#### 4. Verify Setup

```bash
# Check API health
curl http://localhost:8080/health

# Check readiness
curl http://localhost:8080/ready

# Expected: {"status":"ready","checks":{"database":"healthy","storage":"healthy"}}
```

### Environment Configuration

#### Configuration Files

The project supports multiple configuration sources with priority:

1. **Command-line flags** (highest priority)
2. **Environment variables**
3. **Configuration files** (`config/config.yaml`, `config/config.dev.yaml`)
4. **Default values** (lowest priority)

#### Example: Development Configuration

**File**: `config/config.dev.yaml`
```yaml
server:
  rest:
    port: 8080
    enabled: true
  grpc:
    port: 9090
    enabled: true

database:
  type: postgres  # or mongodb, sqlite
  postgres:
    host: localhost
    port: 5432
    user: postgres
    password: postgres
    database: taskdb
    sslmode: disable

storage:
  type: minio  # or local
  minio:
    endpoint: localhost:9000
    accessKey: minioadmin
    secretKey: minioadmin
    bucket: tasks
    useSSL: false

log:
  level: debug  # debug, info, warn, error
  format: text  # json, text

jwt:
  secret: dev-secret-change-in-production
  expirationHours: 24
```

#### Environment Variables

Override any configuration via environment variables:

```bash
# Database configuration
export DATABASE_TYPE=postgres
export DATABASE_POSTGRES_HOST=localhost
export DATABASE_POSTGRES_PORT=5432

# Logging
export LOG_LEVEL=debug
export LOG_FORMAT=text

# JWT
export JWT_SECRET=your-secret-key
export JWT_EXPIRATION_HOURS=24
```

**Pattern**: Configuration paths are converted to uppercase with underscores (e.g., `database.postgres.host` → `DATABASE_POSTGRES_HOST`)

---

## Project Architecture

### Directory Structure

```
golang-basic-project-structure/
├── cmd/api/                  # Application entrypoint
├── internal/                 # Private application code
│   ├── domain/               # Domain layer (entities, interfaces)
│   ├── application/          # Application layer (services, use cases)
│   ├── adapter/              # Adapter layer (handlers, repositories)
│   └── infrastructure/       # Infrastructure layer (DI, config, servers)
├── pkg/                      # Public shared libraries
├── api/                      # API contracts (proto, GraphQL schemas)
├── tests/                    # Test files
├── migrations/               # Database migrations
├── docs/                     # Documentation
├── deployments/              # Deployment configurations
├── config/                   # Configuration files
└── scripts/                  # Utility scripts
```

### Architectural Principles

**Clean Architecture** - Dependency flow: Infrastructure → Adapter → Application → Domain

**Key Rules**:
- Domain layer has **zero external dependencies**
- Adapter layer implements interfaces from Domain/Application
- Infrastructure layer wires everything together via dependency injection

For detailed architecture documentation, see [architecture.md](./architecture.md).

---

## Development Workflow

### Daily Development Cycle

#### 1. Start Development Environment

```bash
# Start all services in background
docker compose up -d

# Or with hot reload in foreground (watch logs)
docker compose up

# API will auto-reload on code changes
```

#### 2. Make Code Changes

- Edit files in `internal/`, `pkg/`, or `cmd/`
- Air detects changes and rebuilds automatically (2-5 seconds)
- No manual restart required

#### 3. Test Changes

```bash
# Run unit tests
make test-unit

# Run specific test
go test -v ./internal/application/service/... -run TestTaskService_CreateTask

# Run integration tests (requires Docker)
make test-integration
```

#### 4. Lint and Format

```bash
# Format code
make fmt

# Run linters
make lint

# Fix auto-fixable issues
make lint-fix
```

#### 5. Commit Changes

```bash
git add .
git commit -m "feat: add task priority filtering"
git push origin feature/task-priority-filter
```

### Hot Reload Development

**Air Configuration** (`.air.toml`):

```toml
[build]
  cmd = "go build -o ./tmp/main cmd/api/main.go"
  bin = "tmp/main"
  include_ext = ["go"]
  exclude_dir = ["tmp", "vendor", "tests"]

[log]
  time = true
```

**How It Works**:
1. Air watches for `.go` file changes
2. Automatically rebuilds the binary
3. Restarts the application
4. Changes are live in 2-5 seconds

**Excluded**:
- `*_test.go` files (tests don't trigger rebuild)
- `tmp/` directory
- `vendor/` directory

---

## Coding Standards

### Go Best Practices

#### 1. Follow Go Idioms

```go
// ✅ Good: Idiomatic Go
func GetUserByID(ctx context.Context, id string) (*User, error) {
    if id == "" {
        return nil, errors.New("id is required")
    }
    // ... implementation
}

// ❌ Bad: Non-idiomatic
func getUserById(context context.Context, id string) (user *User, err error) {
    // ...
}
```

#### 2. Error Handling

```go
// ✅ Good: Explicit error handling
user, err := userService.GetByID(ctx, userID)
if err != nil {
    logger.Error("Failed to get user", "userID", userID, "error", err)
    return nil, err
}

// ❌ Bad: Ignoring errors
user, _ := userService.GetByID(ctx, userID)
```

#### 3. Context Propagation

```go
// ✅ Good: Always pass context as first parameter
func (s *TaskService) CreateTask(ctx context.Context, title string) (*model.Task, error) {
    // Use ctx for database operations, logging, etc.
    return s.taskRepo.Create(ctx, task)
}

// ❌ Bad: No context
func (s *TaskService) CreateTask(title string) (*model.Task, error) {
    return s.taskRepo.Create(nil, task)
}
```

#### 4. Naming Conventions

| Element | Convention | Example |
|---------|------------|---------|
| Files | `snake_case` | `task_service.go` |
| Packages | `lowercase` | `package repository` |
| Structs | `PascalCase` | `type TaskService struct` |
| Interfaces | `PascalCase` with `-er` suffix | `type TaskRepository interface` |
| Functions | `PascalCase` (exported) | `func CreateTask()` |
| Variables | `camelCase` | `var taskCount int` |
| Constants | `PascalCase` or `ALL_CAPS` | `const DefaultTimeout` |

### Code Organization

#### Package Structure

```go
// ✅ Good: Clear package organization
package service

import (
    "context"
    "errors"

    "github.com/yourusername/golang-basic-project-structure/internal/domain/model"
    "github.com/yourusername/golang-basic-project-structure/internal/domain/repository"
)

type TaskService struct {
    taskRepo repository.TaskRepository
    logger   logger.Logger
}
```

#### Interface Placement

```go
// ✅ Good: Define interfaces where they're used (consumer side)
// internal/domain/repository/task_repository.go
package repository

type TaskRepository interface {
    Create(ctx context.Context, task *model.Task) error
    GetByID(ctx context.Context, id string) (*model.Task, error)
}

// ❌ Bad: Don't define interfaces in implementation packages
```

### Documentation

#### Function Documentation

```go
// CreateTask creates a new task for the specified user.
//
// Parameters:
//   - ctx: Request context for cancellation and timeouts
//   - userID: ID of the user creating the task
//   - title: Task title (1-200 characters)
//
// Returns:
//   - *model.Task: The created task with generated ID
//   - error: Validation or database errors
//
// Example:
//   task, err := service.CreateTask(ctx, "user-123", "Complete project")
func (s *TaskService) CreateTask(ctx context.Context, userID, title string) (*model.Task, error) {
    // ... implementation
}
```

#### Package Documentation

```go
// Package service provides business logic services for the Task Management application.
//
// Services coordinate domain entities and repositories to implement use cases.
// All services are stateless and thread-safe.
package service
```

### golangci-lint Configuration

**File**: `.golangci.yml`
```yaml
linters:
  enable:
    - gofmt          # Check formatting
    - goimports      # Check imports
    - govet          # Go vet analysis
    - errcheck       # Check error handling
    - staticcheck    # Static analysis
    - gosimple       # Simplify code
    - ineffassign    # Detect ineffectual assignments
    - unused         # Find unused code
    - misspell       # Fix spelling errors

linters-settings:
  gofmt:
    simplify: true

  goimports:
    local-prefixes: github.com/yourusername/golang-basic-project-structure

run:
  timeout: 5m
  tests: false  # Don't lint test files
```

**Run Linter**:
```bash
make lint
```

---

## Testing

### Testing Strategy

#### Test Pyramid

```
       ┌─────────┐
       │   E2E   │  (10% - Full user journeys)
       └─────────┘
     ┌─────────────┐
     │ Integration │  (30% - Component integration)
     └─────────────┘
   ┌───────────────────┐
   │    Unit Tests     │  (60% - Business logic)
   └───────────────────┘
```

**Target Coverage**: 80%+ for business logic (`internal/domain`, `internal/application`)

### Unit Tests

**Location**: Next to source files (`*_test.go`)

**Example**:
```go
// internal/application/service/task_service_test.go
package service_test

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/yourusername/golang-basic-project-structure/internal/application/service"
    "github.com/yourusername/golang-basic-project-structure/internal/domain/model"
    "github.com/yourusername/golang-basic-project-structure/tests/mocks"
)

func TestTaskService_CreateTask(t *testing.T) {
    // Arrange
    mockRepo := mocks.NewMockTaskRepository(t)
    logger := logger.NewNoop()
    service := service.NewTaskService(mockRepo, logger)

    ctx := context.Background()
    userID := "user-123"
    title := "Test Task"

    // Expect repository call
    mockRepo.EXPECT().
        Create(ctx, gomock.Any()).
        Return(nil)

    // Act
    task, err := service.CreateTask(ctx, userID, title)

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, task)
    assert.Equal(t, title, task.Title)
    assert.Equal(t, userID, task.UserID)
    assert.Equal(t, model.TaskStatusPending, task.Status)
}

func TestTaskService_CreateTask_ValidationError(t *testing.T) {
    // Test validation errors
    mockRepo := mocks.NewMockTaskRepository(t)
    service := service.NewTaskService(mockRepo, logger.NewNoop())

    // Empty title should fail
    task, err := service.CreateTask(context.Background(), "user-123", "")

    assert.Error(t, err)
    assert.Nil(t, task)
}
```

**Run Unit Tests**:
```bash
# All unit tests
make test-unit

# Specific package
go test -v ./internal/application/service/...

# With coverage
go test -v -cover ./internal/...
```

### Integration Tests

**Location**: `tests/integration/`

**Example**:
```go
// tests/integration/task_repository_test.go
package integration_test

import (
    "context"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
    "github.com/yourusername/golang-basic-project-structure/internal/adapter/repository/postgres"
    "github.com/yourusername/golang-basic-project-structure/internal/domain/model"
)

func TestPostgresTaskRepository_Integration(t *testing.T) {
    // Skip in short mode
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Setup PostgreSQL testcontainer
    ctx := context.Background()
    postgresContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: testcontainers.ContainerRequest{
            Image:        "postgres:16-alpine",
            ExposedPorts: []string{"5432/tcp"},
            Env: map[string]string{
                "POSTGRES_PASSWORD": "test",
                "POSTGRES_DB":       "testdb",
            },
            WaitingFor: wait.ForListeningPort("5432/tcp"),
        },
        Started: true,
    })
    assert.NoError(t, err)
    defer postgresContainer.Terminate(ctx)

    // Get connection details
    host, _ := postgresContainer.Host(ctx)
    port, _ := postgresContainer.MappedPort(ctx, "5432")

    // Connect to database
    db, err := gorm.Open(postgres.Open(fmt.Sprintf(
        "host=%s port=%s user=postgres password=test dbname=testdb sslmode=disable",
        host, port.Port(),
    )), &gorm.Config{})
    assert.NoError(t, err)

    // Run migrations
    db.AutoMigrate(&model.Task{})

    // Create repository
    repo := postgres.NewTaskRepository(db)

    // Test Create
    task := &model.Task{
        ID:     "test-task-1",
        UserID: "test-user-1",
        Title:  "Integration Test Task",
    }

    err = repo.Create(ctx, task)
    assert.NoError(t, err)

    // Test GetByID
    retrieved, err := repo.GetByID(ctx, task.ID)
    assert.NoError(t, err)
    assert.Equal(t, task.Title, retrieved.Title)
}
```

**Run Integration Tests**:
```bash
# All integration tests (requires Docker)
make test-integration

# Skip integration tests
go test -short ./...
```

### E2E Tests

**Location**: `tests/e2e/`

**Purpose**: Test complete user workflows across all layers

**Example**:
```go
// tests/e2e/user_journey_test.go
package e2e_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestUserJourney_RegisterLoginCreateTask(t *testing.T) {
    baseURL := "http://localhost:8080/api/v1"

    // 1. Register user
    registerReq := map[string]string{
        "email":    "e2e@example.com",
        "name":     "E2E User",
        "password": "E2EPass123!",
    }
    registerBody, _ := json.Marshal(registerReq)

    resp, err := http.Post(baseURL+"/auth/register", "application/json", bytes.NewBuffer(registerBody))
    assert.NoError(t, err)
    assert.Equal(t, http.StatusCreated, resp.StatusCode)

    var registerResp struct {
        Token string `json:"token"`
        User  struct {
            ID string `json:"id"`
        } `json:"user"`
    }
    json.NewDecoder(resp.Body).Decode(&registerResp)
    token := registerResp.Token

    // 2. Create task
    taskReq := map[string]string{
        "title":    "E2E Test Task",
        "priority": "HIGH",
    }
    taskBody, _ := json.Marshal(taskReq)

    req, _ := http.NewRequest("POST", baseURL+"/tasks", bytes.NewBuffer(taskBody))
    req.Header.Set("Authorization", "Bearer "+token)
    req.Header.Set("Content-Type", "application/json")

    client := &http.Client{}
    resp, err = client.Do(req)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusCreated, resp.StatusCode)

    var taskResp struct {
        ID string `json:"id"`
    }
    json.NewDecoder(resp.Body).Decode(&taskResp)

    // 3. Verify task created
    req, _ = http.NewRequest("GET", baseURL+"/tasks/"+taskResp.ID, nil)
    req.Header.Set("Authorization", "Bearer "+token)

    resp, err = client.Do(req)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
}
```

**Run E2E Tests**:
```bash
# Start services first
docker compose up -d

# Run E2E tests
make test-e2e
```

### Test Coverage

**Generate Coverage Report**:
```bash
# Run tests with coverage
make test-coverage

# Open HTML report
open coverage.html
```

**Coverage Report**:
```
github.com/yourusername/golang-basic-project-structure/internal/domain/model          95.2%
github.com/yourusername/golang-basic-project-structure/internal/application/service  87.3%
github.com/yourusername/golang-basic-project-structure/internal/adapter/repository   82.1%
---
TOTAL                                                                                 85.4%
```

---

## Code Generation

### Protocol Buffers (gRPC)

**Generate gRPC code from `.proto` files**:

```bash
# Generate all proto files
make proto

# Or manually
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    api/proto/task/v1/task.proto
```

**Generated Files**:
- `api/proto/task/v1/task.pb.go` - Message types
- `api/proto/task/v1/task_grpc.pb.go` - Service stubs

### Mock Generation (gomock)

**Generate mocks for testing**:

```bash
# Generate all mocks
make mocks

# Or manually for specific interface
mockgen -source=internal/domain/repository/task_repository.go \
    -destination=tests/mocks/mock_task_repository.go \
    -package=mocks
```

**Generated Mocks**:
- `tests/mocks/mock_task_repository.go`
- `tests/mocks/mock_user_repository.go`
- `tests/mocks/mock_file_storage.go`

---

## Database Development

### Migrations

**Create New Migration**:
```bash
# PostgreSQL
migrate create -ext sql -dir migrations/postgres -seq add_task_tags_table

# MongoDB
touch migrations/mongodb/003_add_indexes.js
```

**Apply Migrations**:
```bash
# PostgreSQL
make migrate-up

# Rollback
make migrate-down
```

**Migration Example** (`migrations/postgres/000002_add_task_tags.up.sql`):
```sql
CREATE TABLE IF NOT EXISTS task_tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    tag VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(task_id, tag)
);

CREATE INDEX idx_task_tags_task_id ON task_tags(task_id);
CREATE INDEX idx_task_tags_tag ON task_tags(tag);
```

### Seeding Data

**Seed Development Data**:
```bash
# Seed PostgreSQL
./scripts/seed.sh postgres

# Seed MongoDB
./scripts/seed.sh mongodb

# Clean and reseed
./scripts/seed.sh postgres --clean
```

**Seed Script** (`scripts/seed.sh`):
```bash
#!/bin/bash
DB_TYPE=${1:-postgres}

case $DB_TYPE in
  postgres)
    psql -h localhost -U postgres -d taskdb << EOF
      INSERT INTO users (id, email, name, password_hash) VALUES
        ('550e8400-e29b-41d4-a716-446655440000', 'admin@example.com', 'Admin User', '$2a$10$...'),
        ('550e8400-e29b-41d4-a716-446655440001', 'john@example.com', 'John Doe', '$2a$10$...');
EOF
    ;;
  mongodb)
    mongosh taskdb << EOF
      db.users.insertMany([
        { _id: '550e8400-e29b-41d4-a716-446655440000', email: 'admin@example.com', name: 'Admin User' },
        { _id: '550e8400-e29b-41d4-a716-446655440001', email: 'john@example.com', name: 'John Doe' }
      ]);
EOF
    ;;
esac
```

---

## Debugging

### VSCode Debugger Configuration

**File**: `.vscode/launch.json`
```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug API Server",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/api",
      "env": {
        "DATABASE_TYPE": "postgres",
        "LOG_LEVEL": "debug"
      },
      "args": []
    },
    {
      "name": "Attach to Docker Container",
      "type": "go",
      "request": "attach",
      "mode": "remote",
      "remotePath": "/app",
      "port": 2345,
      "host": "localhost",
      "showLog": true
    }
  ]
}
```

### Debug in Docker Container

**1. Start API with Delve**:
```bash
docker compose run --rm -p 8080:8080 -p 2345:2345 api-dev \
  dlv debug --headless --listen=:2345 --api-version=2 cmd/api/main.go
```

**2. Attach VSCode Debugger**:
- Press F5 in VSCode
- Select "Attach to Docker Container"
- Set breakpoints and debug

---

## Common Tasks

### Adding a New API Endpoint

**1. Define Domain Entity** (`internal/domain/model/tag.go`):
```go
type Tag struct {
    ID        string
    Name      string
    Color     string
    CreatedAt time.Time
}
```

**2. Define Repository Interface** (`internal/domain/repository/tag_repository.go`):
```go
type TagRepository interface {
    Create(ctx context.Context, tag *model.Tag) error
    GetByID(ctx context.Context, id string) (*model.Tag, error)
}
```

**3. Implement Repository** (`internal/adapter/repository/postgres/tag_repository.go`):
```go
type PostgresTagRepository struct {
    db *gorm.DB
}

func (r *PostgresTagRepository) Create(ctx context.Context, tag *model.Tag) error {
    return r.db.WithContext(ctx).Create(tag).Error
}
```

**4. Create Service** (`internal/application/service/tag_service.go`):
```go
type TagService struct {
    tagRepo repository.TagRepository
}

func (s *TagService) CreateTag(ctx context.Context, name, color string) (*model.Tag, error) {
    tag := &model.Tag{
        ID:    uuid.New().String(),
        Name:  name,
        Color: color,
    }
    return tag, s.tagRepo.Create(ctx, tag)
}
```

**5. Add REST Handler** (`internal/adapter/api/rest/handler/tag_handler.go`):
```go
func (h *TagHandler) CreateTag(w http.ResponseWriter, r *http.Request) {
    var req struct {
        Name  string `json:"name"`
        Color string `json:"color"`
    }

    json.NewDecoder(r.Body).Decode(&req)

    tag, err := h.tagService.CreateTag(r.Context(), req.Name, req.Color)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(tag)
}
```

**6. Register Route** (`internal/adapter/api/rest/router.go`):
```go
r.Post("/tags", tagHandler.CreateTag)
```

### Database Migration Workflow

```bash
# 1. Create migration
migrate create -ext sql -dir migrations/postgres -seq your_migration_name

# 2. Edit up/down files
# migrations/postgres/000003_your_migration_name.up.sql
# migrations/postgres/000003_your_migration_name.down.sql

# 3. Apply migration
make migrate-up

# 4. Verify
psql -h localhost -U postgres -d taskdb -c '\dt'

# 5. Rollback if needed
make migrate-down
```

---

## Troubleshooting

### Common Issues

#### Port Already in Use

**Error**: `bind: address already in use`

**Solution**:
```bash
# Find process using port
lsof -i :8080

# Kill process
kill -9 <PID>

# Or change port in docker-compose.yml
```

#### Database Connection Errors

**Error**: `failed to connect to database`

**Solution**:
```bash
# Check database is running
docker compose ps postgres

# View database logs
docker compose logs postgres

# Verify connection manually
docker compose exec postgres psql -U postgres -d taskdb -c 'SELECT 1'
```

#### Hot Reload Not Working

**Error**: Air not detecting file changes

**Solution**:
```bash
# Ensure Air is running
docker compose logs -f api-dev | grep air

# Check file permissions
chmod -R 755 .

# Restart container
docker compose restart api-dev
```

#### Test Failures

**Error**: Tests fail with "connection refused"

**Solution**:
```bash
# Start test dependencies
docker compose up -d postgres mongodb

# Wait for services to be healthy
docker compose ps

# Run tests again
make test
```

---

## Contributing

### Contribution Workflow

1. **Fork** the repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Make** changes following coding standards
4. **Write** tests for new functionality
5. **Run** tests and linters (`make test lint`)
6. **Commit** changes (`git commit -m 'feat: add amazing feature'`)
7. **Push** to branch (`git push origin feature/amazing-feature`)
8. **Create** Pull Request

### Commit Message Convention

Follow **Conventional Commits**:

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types**:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting)
- `refactor`: Code refactoring
- `test`: Test additions or changes
- `chore`: Build process or tooling changes

**Examples**:
```
feat(api): add task filtering by priority

Implement priority filtering for task list endpoint.
Supports LOW, MEDIUM, HIGH, URGENT values.

Closes #123
```

```
fix(auth): validate JWT expiration correctly

Previous implementation didn't handle timezone differences.
Now using UTC timestamps for consistent validation.
```

### Pull Request Checklist

- [ ] Code follows project coding standards
- [ ] All tests pass (`make test`)
- [ ] Linters pass (`make lint`)
- [ ] Documentation updated (if needed)
- [ ] Commit messages follow convention
- [ ] No breaking changes (or documented)
- [ ] Added tests for new functionality
- [ ] Branch is up-to-date with main

---

## Additional Resources

- [Architecture Documentation](./architecture.md)
- [REST API Documentation](./api-rest.md)
- [gRPC API Documentation](./api-grpc.md)
- [Go Official Documentation](https://golang.org/doc/)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Effective Go](https://golang.org/doc/effective_go)

---

**Last Updated**: 2025-10-30
