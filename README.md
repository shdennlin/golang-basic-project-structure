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

### Database Configuration

The project supports multiple database backends demonstrating database-agnostic architecture patterns. You can switch between databases by changing the `DATABASE_TYPE` environment variable or the `database.type` configuration value.

#### Supported Databases

- **PostgreSQL** (Primary, Recommended) - Full relational database with ACID compliance
- **MongoDB** (Alternative) - Document database for demonstrating NoSQL patterns
- **SQLite** (Testing) - Lightweight database for development and testing

#### PostgreSQL Configuration (Default)

PostgreSQL is the recommended database for production use with full support for all features.

**Docker Compose** (Recommended):
```bash
# Start with PostgreSQL (default)
docker compose up -d

# Services will use PostgreSQL automatically
```

**Manual Configuration**:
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
    sslmode: disable
    maxOpenConns: 25
    maxIdleConns: 5
    connMaxLifetime: 5m
```

**Environment Variables**:
```bash
DATABASE_TYPE=postgres
DATABASE_POSTGRES_HOST=localhost
DATABASE_POSTGRES_PORT=5432
DATABASE_POSTGRES_USER=postgres
DATABASE_POSTGRES_PASSWORD=postgres
DATABASE_POSTGRES_DATABASE=taskdb
DATABASE_POSTGRES_SSLMODE=disable
```

#### MongoDB Configuration (Alternative)

MongoDB demonstrates document-oriented storage with embedded attachments pattern.

**Docker Compose**:
```bash
# Change database type in docker-compose.yml
# Set: DATABASE_TYPE: "mongodb"
docker compose up -d

# Or override via environment
DATABASE_TYPE=mongodb docker compose up -d
```

**Configuration**:
```yaml
# config/config.yaml
database:
  type: mongodb
  mongodb:
    uri: mongodb://admin:admin@localhost:27017
    database: taskdb
    timeout: 10s
    maxPoolSize: 100
```

**Environment Variables**:
```bash
DATABASE_TYPE=mongodb
DATABASE_MONGODB_URI=mongodb://admin:admin@localhost:27017
DATABASE_MONGODB_DATABASE=taskdb
```

**Initialize MongoDB** (First time only):
```bash
# Run initialization script to create collections and indexes
docker compose exec mongodb mongosh taskdb /docker-entrypoint-initdb.d/init.js

# Or copy and run manually
docker cp migrations/mongodb/init.js golang-template-mongodb:/tmp/
docker compose exec mongodb mongosh taskdb /tmp/init.js
```

#### SQLite Configuration (Testing)

SQLite is perfect for local development and testing without external dependencies.

**Configuration**:
```yaml
# config/config.yaml
database:
  type: sqlite
  sqlite:
    path: ./data/taskdb.sqlite
    maxOpenConns: 1
```

**Environment Variables**:
```bash
DATABASE_TYPE=sqlite
DATABASE_SQLITE_PATH=./data/taskdb.sqlite
```

**Note**: SQLite uses a single file and doesn't require a separate server.

#### Switching Between Databases

The application is designed to work with any supported database without code changes. Here's how to switch:

**Method 1: Docker Compose (Recommended)**

1. Edit `docker-compose.yml`:
```yaml
# Change this line:
DATABASE_TYPE: "postgres"  # or "mongodb" or "sqlite"
```

2. Restart services:
```bash
docker compose down
docker compose up -d
```

**Method 2: Environment Variable**

```bash
# Stop current services
docker compose down

# Start with different database
DATABASE_TYPE=mongodb docker compose up -d

# Or for local development
export DATABASE_TYPE=mongodb
make run
```

**Method 3: Configuration File**

1. Edit `config/config.yaml` or `config/config.dev.yaml`:
```yaml
database:
  type: mongodb  # Change from 'postgres' to 'mongodb' or 'sqlite'
```

2. Restart the application

#### Seeding Example Data

After switching databases, populate with example data:

```bash
# Seed PostgreSQL
./scripts/seed.sh postgres

# Seed MongoDB
./scripts/seed.sh mongodb

# Seed SQLite
./scripts/seed.sh sqlite

# Clean existing data before seeding
./scripts/seed.sh postgres --clean
```

The seed script creates:
- 3 sample users (admin@example.com, john.doe@example.com, jane.smith@example.com)
- 15 sample tasks with various statuses and priorities
- Passwords: `Admin123!`, `JohnDoe123!`, `JaneSmith123!`

#### Database Feature Comparison

| Feature | PostgreSQL | MongoDB | SQLite |
|---------|-----------|---------|--------|
| Production Ready | ✅ Yes | ✅ Yes | ❌ No (testing only) |
| ACID Transactions | ✅ Full | ⚠️ Limited | ✅ Full |
| Relationships | ✅ Foreign Keys | 🔄 References | ✅ Foreign Keys |
| Attachments | Separate table | Embedded documents | Separate table |
| Full-text Search | ✅ Advanced | ✅ Text indexes | ⚠️ Basic |
| Scalability | ✅ Excellent | ✅ Excellent | ❌ Single file |
| Deployment | Container/Server | Container/Server | File-based |

#### Troubleshooting Database Issues

**PostgreSQL Issues**

```bash
# Check if PostgreSQL is running
docker compose ps postgres

# View PostgreSQL logs
docker compose logs postgres

# Connect to PostgreSQL directly
docker compose exec postgres psql -U postgres -d taskdb

# Check tables
\dt

# Check for connection issues
# Ensure DATABASE_POSTGRES_HOST matches docker-compose service name
```

**MongoDB Issues**

```bash
# Check if MongoDB is running
docker compose ps mongodb

# View MongoDB logs
docker compose logs mongodb

# Connect to MongoDB directly
docker compose exec mongodb mongosh taskdb

# List collections
show collections

# Check indexes
db.users.getIndexes()
db.tasks.getIndexes()

# Common issue: Authentication
# Ensure DATABASE_MONGODB_URI includes credentials
# mongodb://admin:admin@mongodb:27017
```

**SQLite Issues**

```bash
# Check if database file exists
ls -lh data/taskdb.sqlite

# SQLite browser (if installed)
sqlite3 data/taskdb.sqlite

# List tables
.tables

# Check schema
.schema users

# Common issue: File permissions
chmod 644 data/taskdb.sqlite
```

**Health Check**

Verify database connectivity via health endpoint:

```bash
# Check API is healthy
curl http://localhost:8080/health

# Check database + storage readiness
curl http://localhost:8080/ready
# Should return: {"status":"ready","checks":{"database":"healthy","storage":"healthy"}}
```

#### Migration Between Databases

**Warning**: Direct data migration between database types is not automatic. You need to:

1. **Export data** from current database (via API or database tools)
2. **Switch database** type in configuration
3. **Initialize new database** (run migrations/init scripts)
4. **Import data** into new database (via API or seed script)

**Example Migration Workflow**:

```bash
# 1. Export data (example using API)
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/tasks > tasks_backup.json

# 2. Stop services
docker compose down

# 3. Switch to MongoDB
# Edit docker-compose.yml: DATABASE_TYPE: "mongodb"

# 4. Start with new database
docker compose up -d

# 5. Initialize MongoDB
docker compose exec mongodb mongosh taskdb /docker-entrypoint-initdb.d/init.js

# 6. Recreate data
./scripts/seed.sh mongodb
# Or import via API using tasks_backup.json
```

**Note**: For production migrations, use proper backup/restore tools and test thoroughly in staging environment first.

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

### CI/CD Pipeline

This project includes a comprehensive GitHub Actions CI/CD pipeline (`.github/workflows/ci.yml`) that:

- **Lints** code with golangci-lint
- **Tests** with unit, integration, and coverage reporting
- **Security scans** with govulncheck and Gosec
- **Builds** multi-platform binaries (linux/amd64, linux/arm64)
- **Creates** Docker images with multi-arch support
- **Scans** container images with Trivy
- **Generates** SBOM (Software Bill of Materials)
- **Deploys** to staging (develop branch) and production (tags)

**Trigger the pipeline**:
```bash
git push origin main  # Runs full CI/CD
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0  # Builds and deploys to production
```

### Docker

```bash
# Build production image
make docker-build

# Run container
docker run -p 8080:8080 -p 9090:9090 --env-file .env golang-basic-project-structure:latest

# Or use pre-built image from GitHub Container Registry
docker pull ghcr.io/shdennlin/golang-basic-project-structure:latest
```

### Kubernetes

Production-ready Kubernetes manifests are available in `deployments/kubernetes/`:

```bash
# Create namespace (optional)
kubectl create namespace task-api

# Apply configuration (in order)
kubectl apply -f deployments/kubernetes/secret.yaml
kubectl apply -f deployments/kubernetes/configmap.yaml
kubectl apply -f deployments/kubernetes/deployment.yaml
kubectl apply -f deployments/kubernetes/service.yaml

# Check deployment status
kubectl get pods -n task-api
kubectl get services -n task-api

# View logs
kubectl logs -f deployment/task-api -n task-api

# Scale deployment
kubectl scale deployment/task-api --replicas=5

# Update image
kubectl set image deployment/task-api api=ghcr.io/shdennlin/golang-basic-project-structure:v1.0.0
```

**Kubernetes Features**:
- Horizontal Pod Autoscaling (3-10 replicas based on CPU/memory)
- Pod Disruption Budget for high availability
- Health checks (liveness, readiness, startup probes)
- Resource limits and requests
- Security contexts (non-root, read-only filesystem)
- Service Account with RBAC
- ConfigMap for non-sensitive configuration
- Secret management for credentials

## Documentation

Comprehensive documentation is available in the `docs/` directory:

- **[Architecture Overview](docs/architecture.md)** - Clean Architecture principles, DDD patterns, and dependency flow
- **[Development Guide](docs/development.md)** - Setup, workflows, coding standards, testing strategies
- **[REST API Documentation](docs/api-rest.md)** - Complete REST API reference with examples
- **[gRPC API Documentation](docs/api-grpc.md)** - gRPC service documentation with grpcurl examples
- **[Container Architecture](docs/architecture.md#container-architecture)** - Docker Compose setup and deployment guide
- **[Observability Guide](docs/observability.md)** - Logging, metrics, and tracing configuration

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

## Project Status

### ✅ Phase 8 Complete - Production-Ready Template

This template is **production-ready** for use as a Go project foundation. All core features are implemented and validated:

**Implemented Features**:
- ✅ Clean Architecture with all layers (Domain, Application, Adapter, Infrastructure)
- ✅ REST API with OpenAPI 3.0 specification (Spec-Driven Development)
- ✅ gRPC API with Protocol Buffers
- ✅ Database abstraction (PostgreSQL, MongoDB, SQLite)
- ✅ Object storage (MinIO, local filesystem)
- ✅ Complete observability stack (logging, metrics, tracing)
- ✅ Docker containerization with hot reload
- ✅ Kubernetes deployment manifests with autoscaling
- ✅ CI/CD pipeline with security scanning
- ✅ Comprehensive documentation (5 guides)

**Optional Features** (demonstrating pattern extensibility):
- ⏸️ GraphQL API - Pattern demonstrated, implementation deferred (see `api/graphql/` for schema)
- ⏸️ WebSocket API - Pattern demonstrated, real-time updates deferred

**Test Coverage**:
- ✅ Integration test suite (22 tests) validates Phase 8 deliverables
- ✅ Basic security validation (CI includes govulncheck, gosec, trivy)
- ✅ Manual performance validation (<200ms CRUD latency)
- ⏸️ Comprehensive unit test suite - Deferred as template demonstrates patterns

> **Note**: This is a **project template** showcasing architectural patterns and best practices. While production-ready for template use, projects built from this template should implement comprehensive test coverage based on their specific business requirements.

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
