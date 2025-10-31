<!--
Sync Impact Report:
- Version Change: Initial version (template) → 1.0.0
- Rationale: MINOR bump - New comprehensive constitution for Go project with full principle set
- Modified Principles: All principles created from template
  * Library-First → Modular Architecture
  * CLI Interface → Interface Agnostic Design
  * Test-First → Test-Driven Development
  * Integration Testing → Comprehensive Testing Strategy
  * Added: Clean Architecture Layers
  * Added: Database & Storage Abstraction
  * Added: API Interface Flexibility
  * Added: Containerization & Deployment
  * Added: Observability & Monitoring
  * Added: Security First
  * Added: Performance & Scalability
- Added Sections: Development Workflow, Quality Standards, Technology Stack
- Templates Status:
  ✅ plan-template.md - Reviewed, aligns with constitution (Technical Context matches Go ecosystem)
  ✅ spec-template.md - Reviewed, aligns with user story prioritization and testing requirements
  ✅ tasks-template.md - Reviewed, aligns with phased development and parallel execution principles
- Follow-up TODOs: None - all placeholders filled
-->

# Golang Basic Project Structure Constitution

## Core Principles

### I. Modular Architecture

**Rule**: Every feature MUST be organized as independent, cohesive modules with clear boundaries and single responsibilities.

**Requirements**:
- Modules MUST be self-contained with minimal external dependencies
- Each module MUST have a clear, documented purpose and responsibility
- Modules MUST expose well-defined interfaces for interaction
- Internal implementation details MUST NOT leak across module boundaries
- Circular dependencies between modules are STRICTLY FORBIDDEN

**Rationale**: Modular design enables independent development, testing, and maintenance. Clear boundaries reduce coupling and improve system comprehension, making it easier to scale teams and evolve the codebase.

### II. Interface Agnostic Design

**Rule**: Business logic MUST be completely independent of delivery mechanisms. The system MUST support multiple API interfaces (REST, gRPC, GraphQL, WebSocket) simultaneously without code duplication.

**Requirements**:
- Core business logic resides in domain/service layers with NO transport dependencies
- Each API interface (REST, gRPC, etc.) MUST be implemented as thin adapter layers
- Multiple interfaces can be enabled concurrently without conflicts
- Interface implementations MUST NOT contain business logic
- All interfaces MUST share the same underlying domain models and services

**Rationale**: Transport-agnostic design maximizes flexibility and reusability. Business rules remain consistent across all interfaces, reducing maintenance burden and preventing logic drift.

### III. Test-Driven Development (NON-NEGOTIABLE)

**Rule**: Tests MUST be written BEFORE implementation code. The Red-Green-Refactor cycle is MANDATORY for all production code.

**Process**:
1. Write failing tests that specify desired behavior
2. Obtain user/stakeholder approval of test scenarios
3. Verify tests fail (Red phase)
4. Implement minimal code to pass tests (Green phase)
5. Refactor while maintaining passing tests

**Requirements**:
- Tests MUST exist before implementation begins
- NO code may be committed without corresponding tests
- Test coverage MUST be ≥80% for business logic, ≥60% overall
- Tests MUST be runnable in isolation and in parallel

**Rationale**: TDD ensures requirements are clearly understood before coding begins, produces testable designs, prevents regression, and serves as living documentation. This discipline is non-negotiable for maintaining quality at scale.

### IV. Comprehensive Testing Strategy

**Rule**: Multiple testing layers MUST validate system correctness from unit to end-to-end levels.

**Required Test Types**:
- **Unit Tests**: Validate individual functions/methods in isolation (mock all dependencies)
- **Integration Tests**: Validate module interactions with real dependencies (database, cache, etc.)
- **Contract Tests**: Validate API interface contracts (request/response schemas, error codes)
- **End-to-End Tests**: Validate complete user journeys through all system layers

**Coverage Requirements by Layer**:
- Domain/Business Logic: ≥90% unit test coverage
- Service Layer: ≥80% unit + integration test coverage
- API Adapters: 100% contract test coverage
- Critical User Journeys: 100% E2E test coverage

**Rationale**: Layered testing catches different classes of defects. Unit tests catch logic errors quickly, integration tests catch interface mismatches, contract tests ensure API stability, and E2E tests validate real-world scenarios.

### V. Clean Architecture Layers

**Rule**: The system MUST follow Clean Architecture principles with strict dependency direction: Infrastructure → Adapter → Application → Domain.

**Layer Definitions**:
- **Domain Layer** (`internal/domain`): Pure business entities, value objects, domain services. NO external dependencies.
- **Application Layer** (`internal/application`): Use cases, application services, orchestration. Depends ONLY on domain.
- **Adapter Layer** (`internal/adapter`): Interface implementations (REST, gRPC), repositories, external service clients. Depends on application + domain.
- **Infrastructure Layer** (`internal/infrastructure`): Framework setup, dependency injection, configuration. Depends on all layers.

**Dependency Rules**:
- Inner layers (domain) MUST NOT depend on outer layers (adapters, infrastructure)
- Dependencies point INWARD: Infrastructure → Adapter → Application → Domain
- Interfaces defined in inner layers, implemented in outer layers (Dependency Inversion)

**Rationale**: Clean Architecture maximizes testability and maintainability by isolating business logic from frameworks and external dependencies. The dependency rule ensures domain logic remains pure and framework-agnostic.

### VI. Database & Storage Abstraction

**Rule**: Data persistence MUST be abstracted through repository interfaces. The system MUST support multiple databases and storage backends through configuration, not code changes.

**Requirements**:
- Repository interfaces defined in domain layer (`internal/domain/repository`)
- Concrete implementations in adapter layer (`internal/adapter/repository`)
- Support for MULTIPLE database types: PostgreSQL, MySQL, MongoDB, SQLite (for testing)
- Support for MULTIPLE storage backends: Local filesystem, MinIO (S3-compatible), AWS S3, Azure Blob
- Database/storage selection via configuration (environment variables or config files)
- All database access MUST go through repositories (NO direct SQL in business logic)

**Implementation Pattern**:
```
internal/domain/repository/
  ├── user_repository.go        # Interface definition
  └── file_storage.go            # Interface definition

internal/adapter/repository/
  ├── postgres/
  │   └── user_repository.go    # PostgreSQL implementation
  ├── mongodb/
  │   └── user_repository.go    # MongoDB implementation
  └── storage/
      ├── minio_storage.go      # MinIO implementation
      └── s3_storage.go         # AWS S3 implementation
```

**Rationale**: Abstraction enables switching databases/storage without changing business logic, simplifies testing with in-memory implementations, and supports polyglot persistence where different data types use optimal storage.

### VII. API Interface Flexibility

**Rule**: The system MUST provide a unified adapter pattern allowing multiple API interfaces to coexist and be enabled/disabled independently.

**Supported Interfaces**:
- **REST API**: Standard HTTP/JSON API following RESTful principles (using Gin or Echo)
- **gRPC**: High-performance RPC with Protocol Buffers (for microservice communication)
- **GraphQL**: Flexible query language for complex data fetching (using gqlgen)
- **WebSocket**: Real-time bidirectional communication (for live updates)

**Requirements**:
- Each interface implemented in `internal/adapter/api/{rest,grpc,graphql,websocket}/`
- Interfaces share the same application services (NO business logic duplication)
- Enable/disable interfaces via configuration flags
- Each interface has independent routing, middleware, and serialization
- All interfaces return consistent error formats (translated to interface-specific format)

**Configuration Example**:
```yaml
api:
  rest:
    enabled: true
    port: 8080
  grpc:
    enabled: true
    port: 9090
  graphql:
    enabled: false
  websocket:
    enabled: true
```

**Rationale**: Multiple interfaces support diverse client needs (mobile apps prefer REST, backend services prefer gRPC, complex UIs prefer GraphQL) without forcing architectural compromises or code duplication.

### VIII. Containerization & Deployment

**Rule**: The application MUST be containerized following best practices for security, size, and reproducibility. Deployment MUST be automated and infrastructure-as-code.

**Docker Requirements**:
- Multi-stage builds MUST minimize image size (use `alpine` or `distroless` base images)
- Application MUST run as non-root user
- Secrets MUST be injected at runtime (environment variables or mounted secrets), NEVER baked into images
- Health check endpoints MUST be implemented (`/health`, `/ready`)
- Images MUST be tagged with semantic versions and commit SHAs

**Deployment Requirements**:
- Kubernetes manifests provided for production deployment (`deployments/kubernetes/`)
- Docker Compose provided for local development (`docker-compose.yml`)
- Environment-specific configurations (dev, staging, prod) managed via Kustomize or Helm
- Database migrations MUST run automatically on startup or via init containers
- Zero-downtime deployments MUST be supported (rolling updates, readiness probes)

**Rationale**: Containerization ensures consistency across environments, simplifies deployment, and enables modern orchestration platforms. Automation reduces human error and accelerates delivery cycles.

### IX. Observability & Monitoring

**Rule**: The system MUST provide comprehensive observability through structured logging, metrics, and distributed tracing.

**Logging Requirements**:
- Structured JSON logging (using `zap` or `zerolog`) for machine parseability
- Log levels: DEBUG, INFO, WARN, ERROR (configurable per environment)
- Contextual logging with request IDs, user IDs, trace IDs
- NO sensitive data in logs (passwords, tokens, PII)

**Metrics Requirements**:
- Prometheus-compatible metrics endpoint (`/metrics`)
- Track: Request count, latency percentiles (p50, p95, p99), error rates
- Business metrics: User actions, feature usage, conversion funnels
- Resource metrics: CPU, memory, goroutines, database connections

**Tracing Requirements**:
- OpenTelemetry integration for distributed tracing
- Trace all external calls (HTTP, gRPC, database queries)
- Trace IDs propagated across service boundaries

**Rationale**: Observability is essential for debugging production issues, understanding system behavior, and ensuring SLAs. Without comprehensive telemetry, troubleshooting becomes guesswork.

### X. Security First

**Rule**: Security MUST be considered at every layer. The principle of least privilege and defense-in-depth MUST be applied throughout.

**Security Requirements**:
- Authentication & Authorization MUST be enforced at API layer
- Input validation MUST occur at API boundary (prevent injection attacks)
- Sensitive data MUST be encrypted at rest and in transit (TLS 1.3+)
- Dependency scanning MUST run in CI/CD pipeline (using `govulncheck` or Snyk)
- API rate limiting MUST be implemented to prevent abuse
- Database queries MUST use parameterization (prevent SQL injection)
- CORS policies MUST be explicitly configured (NO wildcard `*` in production)

**Secrets Management**:
- Secrets MUST be stored in external secret managers (Kubernetes Secrets, AWS Secrets Manager, HashiCorp Vault)
- NO hardcoded credentials in source code
- Environment variables for secrets in local development only

**Rationale**: Security breaches have catastrophic consequences. Proactive security measures are far cheaper than post-breach remediation. Defense-in-depth ensures multiple barriers against attacks.

### XI. Performance & Scalability

**Rule**: The system MUST be designed for horizontal scalability and meet defined performance SLAs.

**Performance Requirements**:
- API response time: p95 < 200ms, p99 < 500ms (for CRUD operations)
- Throughput: Support ≥1000 requests/second per instance
- Database queries: N+1 queries STRICTLY FORBIDDEN (use eager loading or batching)
- Resource limits: CPU < 2 cores, Memory < 512MB per instance under normal load

**Scalability Requirements**:
- Application MUST be stateless (session data in Redis/external store)
- Support horizontal scaling (add instances to handle load)
- Database connections MUST use connection pooling
- Long-running operations MUST use background jobs (e.g., using `asynq`)
- Caching strategy MUST be implemented (Redis for hot data)

**Optimization Practices**:
- Use Go profiling tools (`pprof`) to identify bottlenecks
- Optimize hot paths identified through profiling
- Use concurrency (goroutines) for I/O-bound operations
- Avoid premature optimization (measure first)

**Rationale**: Performance directly impacts user experience and operational costs. Scalability ensures the system can grow with user demand. Proactive performance management prevents costly emergency optimizations.

## Technology Stack

**Language**: Go 1.21+ (or latest stable version)

**Core Frameworks**:
- **Web Framework**: Gin (for REST API) or Echo (alternative)
- **gRPC**: `google.golang.org/grpc` with Protocol Buffers
- **GraphQL**: `github.com/99designs/gqlgen`
- **Database**: GORM (ORM), `pgx` (PostgreSQL driver), `mongo-go-driver` (MongoDB)
- **Storage**: MinIO Go SDK, AWS SDK for Go
- **Background Jobs**: Asynq (Redis-based task queue)
- **Configuration**: Viper (configuration management)
- **Logging**: Zap or Zerolog (structured logging)
- **Metrics**: Prometheus client library
- **Tracing**: OpenTelemetry Go SDK

**Development Tools**:
- **Linting**: `golangci-lint` (aggregates multiple linters)
- **Testing**: Go's built-in `testing` package, `testify` for assertions
- **Mocking**: `gomock` or `mockery` for generating mocks
- **Migration**: `golang-migrate` for database migrations
- **API Documentation**: Swagger/OpenAPI (using `swaggo/swag`)

**Infrastructure**:
- **Containerization**: Docker with multi-stage builds
- **Orchestration**: Kubernetes (for production), Docker Compose (for local dev)
- **CI/CD**: GitHub Actions, GitLab CI, or Jenkins
- **Secret Management**: Kubernetes Secrets or external vault (HashiCorp Vault)

## Development Workflow

### Project Structure (Standard Layout)

```
golang-basic-project-structure/
├── cmd/                          # Application entrypoints
│   ├── api/                      # Main API server
│   │   └── main.go
│   └── worker/                   # Background worker
│       └── main.go
├── internal/                     # Private application code
│   ├── domain/                   # Domain layer (entities, value objects)
│   │   ├── model/                # Domain models
│   │   └── repository/           # Repository interfaces
│   ├── application/              # Application layer (use cases, services)
│   │   └── service/
│   ├── adapter/                  # Adapter layer (implementations)
│   │   ├── api/                  # API implementations
│   │   │   ├── rest/             # REST API handlers
│   │   │   ├── grpc/             # gRPC service implementations
│   │   │   ├── graphql/          # GraphQL resolvers
│   │   │   └── websocket/        # WebSocket handlers
│   │   └── repository/           # Repository implementations
│   │       ├── postgres/
│   │       ├── mongodb/
│   │       └── storage/
│   └── infrastructure/           # Infrastructure layer (config, DI)
│       ├── config/               # Configuration management
│       ├── database/             # Database connection setup
│       └── server/               # Server initialization
├── pkg/                          # Public reusable libraries
│   ├── logger/                   # Logging utilities
│   ├── errors/                   # Error handling utilities
│   └── middleware/               # Shared middleware
├── api/                          # API contracts
│   ├── proto/                    # Protocol Buffer definitions
│   ├── graphql/                  # GraphQL schemas
│   └── openapi/                  # OpenAPI/Swagger specs
├── migrations/                   # Database migration files
├── tests/                        # Additional test files
│   ├── integration/              # Integration tests
│   └── e2e/                      # End-to-end tests
├── deployments/                  # Deployment configurations
│   ├── docker/                   # Dockerfiles
│   └── kubernetes/               # K8s manifests
├── scripts/                      # Build and utility scripts
├── docs/                         # Project documentation
├── .specify/                     # SpecKit configuration
├── docker-compose.yml            # Local development environment
├── Makefile                      # Build and development commands
├── go.mod                        # Go module definition
└── go.sum                        # Dependency checksums
```

### Development Process

1. **Feature Specification**: All features MUST start with documented specification (using `/speckit.specify`)
2. **Design Planning**: Technical design MUST be documented before implementation (using `/speckit.plan`)
3. **Task Breakdown**: Features MUST be broken into tasks organized by user story (using `/speckit.tasks`)
4. **Implementation**: Follow TDD cycle: Write tests → Verify failure → Implement → Verify success
5. **Code Review**: All code MUST be reviewed before merging (minimum 1 approver)
6. **Continuous Integration**: All tests + linting MUST pass before merge
7. **Documentation**: API changes MUST update OpenAPI specs; architecture changes MUST update docs

### Quality Gates

**Pre-Commit**:
- Run `make lint` (golangci-lint)
- Run `make test-unit` (unit tests)
- Run `make fmt` (code formatting)

**Pre-Merge (CI Pipeline)**:
- All unit tests pass (≥80% coverage for business logic)
- All integration tests pass
- Linting passes (zero errors, warnings reviewed)
- Security scan passes (`govulncheck`)
- Build succeeds (`go build`)

**Pre-Deployment**:
- All E2E tests pass
- Performance benchmarks meet SLAs
- Database migrations tested
- Rollback plan documented

## Quality Standards

### Code Quality

- **Readability**: Code MUST be self-documenting with clear names; comments explain "why" not "what"
- **Simplicity**: Prefer simple, obvious solutions over clever optimizations (unless profiled)
- **Consistency**: Follow Go idioms and standard library patterns
- **Error Handling**: ALL errors MUST be handled explicitly (NO ignored errors: `_`)
- **Concurrency**: Use goroutines judiciously; avoid race conditions (test with `-race` flag)

### Documentation Requirements

- **Public APIs**: ALL exported functions MUST have godoc comments
- **Configuration**: ALL environment variables MUST be documented in README
- **Architecture**: High-level architecture MUST be documented in `docs/architecture.md`
- **API Contracts**: OpenAPI specs MUST be kept in sync with implementation
- **Deployment**: Deployment procedures MUST be documented in `docs/deployment.md`

### Performance Standards

- **Benchmarking**: Performance-critical code MUST have benchmarks (`*_test.go` with `Benchmark*` functions)
- **Profiling**: Use `pprof` to identify bottlenecks before optimizing
- **Load Testing**: Critical endpoints MUST be load tested (e.g., using `k6` or `wrk`)
- **Resource Limits**: Resource usage MUST be monitored in production (CPU, memory, goroutines)

## Governance

### Constitution Authority

This constitution supersedes all other development practices, guidelines, and conventions. When conflicts arise, this document takes precedence.

### Amendment Process

1. **Proposal**: Amendments MUST be proposed via pull request with justification
2. **Discussion**: Team MUST review and discuss proposed changes (minimum 3 business days)
3. **Approval**: Amendments require approval from project maintainers (≥2 approvers)
4. **Version Bump**: Constitution version MUST be incremented following semantic versioning:
   - **MAJOR**: Backward-incompatible principle changes or removals
   - **MINOR**: New principles or sections added
   - **PATCH**: Clarifications, wording improvements, typo fixes
5. **Migration Plan**: Breaking changes MUST include migration guide for existing code
6. **Documentation**: Amendment rationale MUST be documented in commit message and changelog

### Compliance

- **Code Reviews**: ALL pull requests MUST verify compliance with this constitution
- **Complexity Justification**: Deviations MUST be justified in `plan.md` Complexity Tracking section
- **Regular Audits**: Quarterly architecture reviews MUST assess constitution adherence
- **Template Updates**: Constitution changes MUST trigger review of `.specify/templates/*` for consistency

### Related Documents

- **Runtime Guidance**: See `.specify/templates/agent-file-template.md` for agent-specific development guidance
- **Workflow Commands**: See `.specify/templates/commands/*.md` for command execution details
- **Templates**: See `.specify/templates/*.md` for specification, planning, and task templates

**Version**: 1.0.0 | **Ratified**: 2025-10-29 | **Last Amended**: 2025-10-29
