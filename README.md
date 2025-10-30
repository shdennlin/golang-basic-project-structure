# Modern Golang Project Template

A comprehensive, production-ready Go project template demonstrating modern architectural patterns, best practices, and multiple API interfaces. This template provides a working Task Management example application showcasing Clean Architecture, database abstraction, observability, and containerization.

## Features

### 🏗️ Architecture
- **Clean Architecture** with clear separation of concerns (Domain, Application, Adapter, Infrastructure)
- **Domain-Driven Design** patterns with entities, value objects, and repositories
- **Dependency Injection** for testability and flexibility
- **Repository Pattern** for database abstraction

### 🌐 Multiple API Interfaces
- **REST API** with Chi router (lightweight, idiomatic Go)
- **gRPC** for high-performance service-to-service communication
- **GraphQL** with gqlgen for flexible data queries
- **WebSocket** for real-time updates (optional)

### 💾 Database Support
- **PostgreSQL** (primary) with GORM ORM
- **MongoDB** (alternative) for document storage
- **SQLite** for testing
- **Database migrations** with golang-migrate

### 📦 Object Storage
- **MinIO** for S3-compatible object storage
- **Local filesystem** fallback for development

### 📊 Observability
- **Structured Logging** with Zerolog (zero-allocation)
- **Metrics** with Prometheus
- **Distributed Tracing** with OpenTelemetry
- **Health Checks** for readiness and liveness probes

### 🔒 Security
- **JWT Authentication** with token validation
- **Input Validation** with custom validators
- **CORS** middleware
- **Rate Limiting** (configurable)

### 🧪 Testing
- **Unit Tests** with standard Go testing
- **Integration Tests** with testcontainers
- **E2E Tests** for complete user journeys
- **Mocking** with gomock
- **Test Coverage** reporting

### 🐳 Containerization
- **Docker** with multi-stage builds
- **Docker Compose** for local development
- **Kubernetes** manifests for production deployment

### 🛠️ Development Tools
- **Makefile** for common tasks
- **golangci-lint** for code quality
- **Air** for hot reload during development
- **CI/CD** with GitHub Actions (optional)

## Quick Start

### Prerequisites

- **Go** 1.25.3 or higher ([Download](https://golang.org/dl/))
- **Docker** 24+ and Docker Compose 2.0+ ([Download](https://www.docker.com/products/docker-desktop))
- **Make** (optional, but recommended)

### 5-Minute Quick Start

#### 1. Clone and Setup (~1 minute)

```bash
# Clone the repository
git clone https://github.com/shdennlin/golang-basic-project-structure.git
cd golang-basic-project-structure

# Install Go dependencies
go mod download
```

#### 2. Start All Services (~2 minutes)

```bash
# Start all services (PostgreSQL, MongoDB, MinIO, Redis, API)
docker compose up -d

# Wait for services to be healthy (~30 seconds)
docker compose ps  # All services should show "healthy"

# View API logs (optional)
docker compose logs -f api
```

**Services Running**:
- **REST API**: http://localhost:8080
- **gRPC API**: localhost:9090
- **PostgreSQL**: localhost:5432 (user: `postgres`, pass: `postgres`, db: `taskdb`)
- **MongoDB**: localhost:27017 (user: `admin`, pass: `admin`)
- **MinIO**: http://localhost:9000 (console: http://localhost:9001, user: `minioadmin`, pass: `minioadmin`)
- **Redis**: localhost:6379
- **Prometheus Metrics**: http://localhost:8080/metrics

#### 3. Verify API is Running (~30 seconds)

```bash
# Health check
curl http://localhost:8080/health
# Expected: {"status":"healthy","timestamp":"..."}

# Readiness check (verifies database + storage)
curl http://localhost:8080/ready
# Expected: {"status":"ready","checks":{"database":"healthy","storage":"healthy"}}

# Health check on /api/v1 path
curl http://localhost:8080/api/v1/health
# Expected: {"status":"healthy","timestamp":"..."}
```

#### 4. Stop Services

```bash
# Stop all services
docker compose down

# Stop and remove volumes (clean slate)
docker compose down -v
```

### Access Services

- **REST API**: http://localhost:8080
- **gRPC API**: localhost:9090
- **GraphQL**: http://localhost:8081/playground
- **Swagger UI**: http://localhost:8080/swagger/
- **MinIO Console**: http://localhost:9001 (minioadmin/minioadmin)
- **Prometheus Metrics**: http://localhost:8080/metrics

## Development

### Running Locally

```bash
# Install dependencies
go mod download

# Run database migrations
make migrate-up

# Start the API server
make run

# Or with hot reload
make run-watch
```

### Available Make Commands

```bash
make help              # Show all available commands

# Development
make run               # Run API server
make build             # Build binary
make test              # Run all tests
make test-coverage     # Run tests with coverage report
make lint              # Run linters
make fmt               # Format code

# Database
make migrate-up        # Apply migrations
make migrate-down      # Rollback migrations
make db-seed           # Seed test data

# Code Generation
make generate          # Run all code generation
make proto             # Generate gRPC code
make graphql           # Generate GraphQL resolvers
make mocks             # Generate test mocks

# Docker
make docker-build      # Build Docker image
make docker-compose-up # Start all services
```

### Project Structure

```
.
├── cmd/                    # Application entrypoints
│   └── api/               # Main API server
├── internal/              # Private application code
│   ├── domain/            # Domain layer (entities, repositories)
│   ├── application/       # Application layer (use cases, services)
│   ├── adapter/           # Adapter layer (API handlers, repositories)
│   └── infrastructure/    # Infrastructure layer (DB, config, DI)
├── pkg/                   # Public shared libraries
│   ├── logger/            # Logging utilities
│   ├── errors/            # Error handling
│   └── middleware/        # HTTP middleware
├── api/                   # API contracts
│   ├── proto/             # gRPC definitions
│   ├── graphql/           # GraphQL schemas
│   └── openapi/           # REST API specs
├── tests/                 # Test files
│   ├── integration/       # Integration tests
│   └── e2e/               # End-to-end tests
├── migrations/            # Database migrations
├── docs/                  # Documentation
├── deployments/           # Deployment configs
│   ├── docker/            # Dockerfiles
│   └── kubernetes/        # K8s manifests
├── config/                # Configuration files
└── scripts/               # Utility scripts
```

## API Examples

### REST API

#### Register a User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "name": "John Doe",
    "password": "SecurePass123!"
  }'
```

#### Create a Task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project setup",
    "description": "Initialize the Go project template",
    "priority": "HIGH"
  }'
```

#### List Tasks
```bash
curl http://localhost:8080/api/v1/tasks \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### gRPC API

#### Setup grpcurl (gRPC CLI tool)
```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List all available services
grpcurl -plaintext localhost:9090 list

# Describe a specific service
grpcurl -plaintext localhost:9090 describe task.v1.TaskService
```

#### Health Checks
```bash
# Basic health check
grpcurl -plaintext localhost:9090 task.v1.HealthService/Check

# Readiness check (verifies dependencies)
grpcurl -plaintext localhost:9090 task.v1.HealthService/Ready
```

#### User Registration and Authentication
```bash
# Register a new user
grpcurl -plaintext \
  -d '{
    "email": "user@example.com",
    "name": "John Doe",
    "password": "SecurePass123!"
  }' \
  localhost:9090 task.v1.UserService/Register

# Login and get token
grpcurl -plaintext \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }' \
  localhost:9090 task.v1.UserService/Login

# Get current user profile (requires auth token)
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  localhost:9090 task.v1.UserService/GetMe

# Update current user profile
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{"name": "Jane Doe"}' \
  localhost:9090 task.v1.UserService/UpdateMe
```

#### Task Management
```bash
# Create a task
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "title": "Complete gRPC integration",
    "description": "Implement and test gRPC API",
    "priority": 3
  }' \
  localhost:9090 task.v1.TaskService/CreateTask

# Get a specific task
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{"id": "TASK_UUID"}' \
  localhost:9090 task.v1.TaskService/GetTask

# List all tasks with filters
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "status": 1,
    "priority": 3,
    "limit": 10,
    "offset": 0
  }' \
  localhost:9090 task.v1.TaskService/ListTasks

# Update a task
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{
    "id": "TASK_UUID",
    "title": "Updated title",
    "status": 2,
    "priority": 2
  }' \
  localhost:9090 task.v1.TaskService/UpdateTask

# Delete a task
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{"id": "TASK_UUID"}' \
  localhost:9090 task.v1.TaskService/DeleteTask
```

#### Attachment Operations
```bash
# List attachments for a task
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{"task_id": "TASK_UUID"}' \
  localhost:9090 task.v1.TaskService/ListAttachments

# Get download URL for an attachment
grpcurl -plaintext \
  -H "authorization: Bearer YOUR_TOKEN" \
  -d '{"id": "ATTACHMENT_UUID"}' \
  localhost:9090 task.v1.TaskService/GetAttachmentDownloadURL
```

**Note**: For file uploads via gRPC, use a gRPC client library (Go, Python, etc.) as grpcurl doesn't support streaming file uploads directly.

### GraphQL API

Open the GraphQL Playground at http://localhost:8081/playground

```graphql
query {
  me {
    id
    name
    email
    tasks {
      tasks {
        id
        title
        status
        priority
      }
      total
    }
  }
}
```

## Configuration

Configuration can be provided via:
1. **YAML files**: `config/config.yaml`, `config/config.dev.yaml`, `config/config.prod.yaml`
2. **Environment variables**: Override any config value
3. **Command-line flags**: For runtime configuration

### Example Configuration

```yaml
server:
  rest:
    port: 8080
    enabled: true
  grpc:
    port: 9090
    enabled: true
  graphql:
    port: 8081
    enabled: true

database:
  type: postgres  # or mongodb
  postgres:
    host: localhost
    port: 5432
    user: postgres
    password: postgres
    database: taskdb

storage:
  type: minio  # or local
  minio:
    endpoint: localhost:9000
    accessKey: minioadmin
    secretKey: minioadmin
    bucket: tasks
    useSSL: false

log:
  level: info  # debug, info, warn, error
  format: json  # json or console
```

## Testing

### Run Tests

```bash
# All tests
make test

# Unit tests only
make test-unit

# Integration tests (requires Docker)
make test-integration

# With coverage report
make test-coverage
open coverage.html
```

### Writing Tests

#### Unit Test Example
```go
func TestTaskService_CreateTask(t *testing.T) {
    mockRepo := mocks.NewMockTaskRepository(t)
    service := NewTaskService(mockRepo)
    
    mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
    
    task, err := service.CreateTask(context.Background(), "Test Task")
    
    assert.NoError(t, err)
    assert.NotNil(t, task)
}
```

#### Integration Test Example
```go
func TestTaskRepository_Integration(t *testing.T) {
    container, db := setupTestDatabase(t)
    defer container.Terminate(context.Background())
    
    repo := postgres.NewTaskRepository(db)
    task := &model.Task{Title: "Integration Test"}
    
    err := repo.Create(context.Background(), task)
    assert.NoError(t, err)
}
```

## Deployment

### Docker

```bash
# Build image
make docker-build

# Run container
docker run -p 8080:8080 -p 9090:9090 --env-file .env golang-basic-project-structure:latest
```

### Kubernetes

```bash
# Apply manifests
kubectl apply -f deployments/kubernetes/

# Check status
kubectl get pods
kubectl get services

# View logs
kubectl logs -f deployment/task-api
```

## Documentation

- [Architecture Overview](docs/architecture.md)
- [REST API Documentation](docs/api-rest.md)
- [gRPC API Documentation](docs/api-grpc.md)
- [GraphQL API Documentation](docs/api-graphql.md)
- [Development Guide](docs/development.md)

## Technology Stack

- **Language**: Go 1.25.3
- **Web Framework**: Chi v5
- **gRPC**: google.golang.org/grpc v1.60+
- **GraphQL**: 99designs/gqlgen v0.17+
- **ORM**: GORM v1.25+
- **MongoDB**: mongo-driver v1.13+
- **Object Storage**: MinIO Go SDK v7.0+
- **Configuration**: Viper v1.18+
- **Logging**: Zerolog v1.32+
- **Metrics**: Prometheus client v1.18+
- **Tracing**: OpenTelemetry v1.21+
- **Testing**: testify v1.8+, gomock v1.6+, testcontainers v0.27+

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Inspired by Clean Architecture principles
- Following Go Standard Project Layout
- Built with modern Go best practices

---

**Ready to build your next Go application!** 🚀

For detailed documentation, see the [docs/](docs/) directory.
