# Container Architecture Documentation

## Overview

This document describes the containerized architecture of the golang-basic-project-structure application, including service dependencies, volume strategy, network architecture, and development workflow.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                    Docker Host Environment                       │
│                                                                   │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                  app-network (bridge)                       │ │
│  │                                                              │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │ │
│  │  │  PostgreSQL  │  │   MongoDB    │  │    MinIO     │     │ │
│  │  │              │  │              │  │              │     │ │
│  │  │  Port: 5432  │  │ Port: 27017  │  │ Port: 9000/1 │     │ │
│  │  │              │  │              │  │              │     │ │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘     │ │
│  │         │                  │                  │             │ │
│  │  ┌──────────────┐          │                  │             │ │
│  │  │    Redis     │          │                  │             │ │
│  │  │              │          │                  │             │ │
│  │  │  Port: 6379  │          │                  │             │ │
│  │  │              │          │                  │             │ │
│  │  └──────┬───────┘          │                  │             │ │
│  │         │                  │                  │             │ │
│  │         └──────────┬───────┴──────────────────┘             │ │
│  │                    │                                         │ │
│  │              ┌─────▼──────┐                                 │ │
│  │              │  API Server │                                │ │
│  │              │             │                                │ │
│  │              │ REST: 8080  │  (Development mode has         │ │
│  │              │ gRPC: 9090  │   debugger port: 2345)         │ │
│  │              │ GraphQL:8081│                                │ │
│  │              │ WebSocket:  │                                │ │
│  │              │       8082  │                                │ │
│  │              └─────────────┘                                │ │
│  │                                                              │ │
│  └──────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                    Persistent Volumes                        │ │
│  │                                                              │ │
│  │  postgres_data  │  mongodb_data  │  minio_data  │  redis_data│
│  │                                                              │ │
│  └──────────────────────────────────────────────────────────────┘ │
└───────────────────────────────────────────────────────────────────┘
```

## Services

### 1. PostgreSQL Database

**Image**: `postgres:16-alpine`
**Container Name**: `golang-template-postgres`
**Port**: `5432`

**Purpose**: Primary relational database for structured task data

**Configuration**:
- Default user: `postgres`
- Default password: `postgres` (change in production!)
- Default database: `taskdb`
- SSL Mode: Disabled for development

**Volumes**:
- `postgres_data:/var/lib/postgresql/data` - Persistent database storage
- `./migrations/postgres:/docker-entrypoint-initdb.d` - Auto-run initialization scripts

**Optimizations**:
- **tmpfs mounts**: `/tmp` and `/var/run/postgresql` for faster temporary operations
- **Healthcheck**: Verifies database readiness with `pg_isready -U postgres -d taskdb`
- **Performance tuning**: Socket directory in memory for faster IPC

**Backup Strategy**: Volume labeled for backup (`com.golang-template.backup: true`)

---

### 2. MongoDB Database

**Image**: `mongo:7-jammy`
**Container Name**: `golang-template-mongodb`
**Port**: `27017`

**Purpose**: Alternative NoSQL database option for flexible schema

**Configuration**:
- Root user: `admin`
- Root password: `admin` (change in production!)
- Database: `taskdb`

**Volumes**:
- `mongodb_data:/data/db` - Persistent database storage
- `./migrations/mongodb:/docker-entrypoint-initdb.d` - Auto-run initialization scripts

**Optimizations**:
- **tmpfs mount**: `/tmp` for temporary operations
- **Healthcheck**: Verifies connectivity with `mongosh --eval db.adminCommand('ping')`

**Backup Strategy**: Volume labeled for backup (`com.golang-template.backup: true`)

---

### 3. MinIO Object Storage

**Image**: `minio/minio:latest`
**Container Name**: `golang-template-minio`
**Ports**:
- `9000` - API endpoint
- `9001` - Console UI

**Purpose**: S3-compatible object storage for file uploads and attachments

**Configuration**:
- Access Key: `minioadmin`
- Secret Key: `minioadmin` (change in production!)
- Bucket: `tasks`
- SSL: Disabled for development

**Volumes**:
- `minio_data:/data` - Persistent object storage

**Healthcheck**: Verifies service liveness with curl to `/minio/health/live`

**Backup Strategy**: Volume labeled for backup (`com.golang-template.backup: true`)

---

### 4. Redis Cache

**Image**: `redis:7-alpine`
**Container Name**: `golang-template-redis`
**Port**: `6379`

**Purpose**: In-memory cache for session data, rate limiting, and performance optimization

**Configuration**:
- No password (development only)
- Database: 0

**Volumes**:
- `redis_data:/data` - Optional persistence (AOF enabled)

**Healthcheck**: Verifies availability with `redis-cli ping`

**Backup Strategy**: Volume NOT labeled for backup (cache can be regenerated)

---

### 5. API Server (Production Mode)

**Profile**: `production`
**Dockerfile**: `deployments/docker/Dockerfile`
**Container Name**: `golang-template-api`

**Ports**:
- `8080` - REST API
- `9090` - gRPC API
- `8081` - GraphQL API
- `8082` - WebSocket API

**Purpose**: Production-optimized application server with multi-protocol support

**Build Strategy**:
- Multi-stage build (golang:1.25-alpine → alpine:3.19)
- Static binary with CGO disabled
- Non-root user execution (security)
- Minimal image size (~50MB)

**Dependencies**: Waits for all database and storage services to be healthy before starting

**Healthcheck**: Verifies REST API health endpoint (`/health`)

---

### 6. API Server (Development Mode)

**Profile**: `development` (default)
**Dockerfile**: `deployments/docker/Dockerfile.dev`
**Container Name**: `golang-template-api-dev`

**Ports**:
- `8080` - REST API
- `9090` - gRPC API
- `8081` - GraphQL API
- `8082` - WebSocket API
- `2345` - **Delve debugger** (for IDE debugging)

**Purpose**: Development-optimized server with hot reload and debugging capabilities

**Special Features**:
- **Air hot reload**: Automatically rebuilds and restarts on code changes
- **Delve debugger**: Full debugging support for IDEs (VSCode, GoLand)
- **Source code mounting**: Live code sync without rebuild
- **Verbose logging**: `LOG_LEVEL=debug`, `LOG_FORMAT=text`

**Volumes**:
- `.:/app` - Bind mount for source code (enables hot reload)
- `/app/tmp` - Excludes temporary build artifacts from host

**Development Tools Included**:
- Air (github.com/cosmtrek/air) - Hot reload
- Delve (github.com/go-delve/delve) - Debugger
- Git, Make, Bash - Build tools

---

## Network Architecture

### Bridge Network: `app-network`

All services communicate through a dedicated Docker bridge network, providing:
- **Service discovery**: Services can reference each other by container name
- **Network isolation**: Services are isolated from the host network
- **Internal DNS**: Automatic DNS resolution for service names

**Service Communication Examples**:
```go
// API connects to PostgreSQL
DATABASE_POSTGRES_HOST: postgres  // Resolves to PostgreSQL container IP

// API connects to MongoDB
DATABASE_MONGODB_URI: mongodb://admin:admin@mongodb:27017

// API connects to MinIO
STORAGE_MINIO_ENDPOINT: minio:9000

// API connects to Redis
REDIS_HOST: redis
```

---

## Volume Strategy

### Named Volumes (Persistent Data)

All data volumes use Docker's `local` driver with labels for management:

| Volume | Purpose | Backup | Path |
|--------|---------|--------|------|
| `postgres_data` | PostgreSQL database files | ✅ Yes | `/var/lib/postgresql/data` |
| `mongodb_data` | MongoDB database files | ✅ Yes | `/data/db` |
| `minio_data` | MinIO object storage | ✅ Yes | `/data` |
| `redis_data` | Redis persistence (AOF) | ❌ No | `/data` |

**Volume Labels**:
```yaml
com.golang-template.description: "Service description"
com.golang-template.service: "service-name"
com.golang-template.backup: "true/false"
```

**Backup Strategy**:
```bash
# List volumes marked for backup
docker volume ls --filter label=com.golang-template.backup=true

# Backup a specific volume
docker run --rm -v postgres_data:/data -v $(pwd):/backup alpine tar czf /backup/postgres_backup.tar.gz /data

# Restore a volume
docker run --rm -v postgres_data:/data -v $(pwd):/backup alpine tar xzf /backup/postgres_backup.tar.gz -C /
```

### tmpfs Mounts (Temporary Data)

**Performance Optimization**: Temporary data stored in memory instead of disk

- **PostgreSQL**:
  - `/tmp` - Temporary files
  - `/var/run/postgresql` - Unix socket directory (faster IPC)
- **MongoDB**:
  - `/tmp` - Temporary operations

**Benefits**:
- Faster I/O for temporary operations
- Reduced disk wear
- Automatic cleanup on container restart
- No persistence overhead

---

## Health Checks

All services implement health checks to ensure proper startup ordering and availability monitoring.

### Health Check Configuration

| Service | Command | Interval | Timeout | Start Period |
|---------|---------|----------|---------|--------------|
| PostgreSQL | `pg_isready -U postgres -d taskdb` | 5s | 3s | 10s |
| MongoDB | `mongosh --eval db.adminCommand('ping')` | 5s | 3s | 10s |
| MinIO | `curl http://localhost:9000/minio/health/live` | 5s | 3s | 10s |
| Redis | `redis-cli ping` | 5s | 3s | 5s |
| API | `curl http://localhost:8080/health` | 10s | 5s | 30s |

### Dependency Ordering

The API server uses `depends_on` with health conditions to ensure services start in the correct order:

```yaml
depends_on:
  postgres:
    condition: service_healthy
  mongodb:
    condition: service_healthy
  minio:
    condition: service_healthy
  redis:
    condition: service_healthy
```

**Startup Flow**:
1. All database and storage services start in parallel
2. Each service runs health checks every 5 seconds
3. Once all dependencies are healthy, API server starts
4. API server has 30-second startup grace period
5. API health check verifies full application readiness

---

## Development Workflow

### Quick Start (Development Mode - Default)

```bash
# Start all services in development mode with hot reload
docker compose up

# The api-dev service starts automatically (default profile)
# Air monitors code changes and rebuilds automatically
```

### Production Mode

```bash
# Start all services in production mode
docker compose --profile production up

# Uses production Dockerfile with optimized build
```

### Common Development Commands

```bash
# Start in background
docker compose up -d

# View logs
docker compose logs -f api-dev

# Restart specific service
docker compose restart api-dev

# Stop all services (keeps data)
docker compose down

# Stop all services and delete volumes (fresh start)
docker compose down -v

# Rebuild containers after Dockerfile changes
docker compose up --build

# Access a service shell
docker compose exec api-dev sh
docker compose exec postgres psql -U postgres -d taskdb
```

### Hot Reload Development

When running in development mode:

1. Edit any `.go` file in the project
2. Air detects the change automatically
3. Air rebuilds the application
4. Air restarts the server
5. Changes are live in 2-5 seconds

**Air Configuration**: `.air.toml`
- Watches: `**/*.go` files (excludes `*_test.go`)
- Build command: `go build -o ./tmp/main cmd/api/main.go`
- Exclusions: `tmp/`, `vendor/`, `testdata/`, etc.

### Debugging with Delve

#### VSCode Configuration

Create `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Connect to Docker",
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

#### Start API in Debug Mode

```bash
# Override CMD to use Delve instead of Air
docker compose run --rm -p 8080:8080 -p 2345:2345 api-dev \
  dlv debug --headless --listen=:2345 --api-version=2 cmd/api/main.go
```

#### Attach Debugger

1. Start the container in debug mode (above)
2. In VSCode, press F5 or select "Run > Start Debugging"
3. Choose "Connect to Docker" configuration
4. Set breakpoints and debug normally

---

## Data Persistence

### Development Environment

Data persists across `docker compose down` and `docker compose up` cycles by default.

```bash
# Keep data
docker compose down

# Delete all data (fresh start)
docker compose down -v
```

### Database Initialization

#### PostgreSQL

Place SQL scripts in `migrations/postgres/`:
```bash
migrations/postgres/
├── 01_init.sql
├── 02_schema.sql
└── 03_seed.sql
```

Scripts run automatically on first container startup (only when volume is empty).

#### MongoDB

Place JavaScript files in `migrations/mongodb/`:
```bash
migrations/mongodb/
├── 01_init.js
├── 02_collections.js
└── 03_seed.js
```

### MinIO Buckets

MinIO buckets are created automatically by the application on first request.

---

## Environment Variables

### Complete Environment Configuration

All services use environment variables for configuration. See `docker-compose.yml` for full list.

**Key Differences Between Modes**:

| Variable | Development | Production |
|----------|-------------|------------|
| `ENVIRONMENT` | `development` | `production` |
| `LOG_LEVEL` | `debug` | `info` |
| `LOG_FORMAT` | `text` | `json` |
| `JWT_SECRET` | Dev default | **MUST be set** |

**Security Warning**: All default credentials MUST be changed for production deployment!

---

## Troubleshooting

### Container Won't Start

```bash
# Check service status
docker compose ps

# View service logs
docker compose logs api-dev
docker compose logs postgres

# Check health status
docker inspect golang-template-api-dev | grep -A 10 Health
```

### Database Connection Errors

```bash
# Verify database is healthy
docker compose ps postgres

# Check database logs
docker compose logs postgres

# Test database connection manually
docker compose exec postgres psql -U postgres -d taskdb -c '\l'
```

### Hot Reload Not Working

```bash
# Ensure source code is mounted
docker compose exec api-dev ls -la /app

# Check Air is running
docker compose exec api-dev ps aux | grep air

# View Air logs
docker compose logs -f api-dev
```

### Port Conflicts

If ports are already in use:

```bash
# Check what's using the port
lsof -i :8080
lsof -i :5432

# Option 1: Stop conflicting service
# Option 2: Change port mapping in docker-compose.yml
```

### Slow Performance on macOS

Docker Desktop on macOS has performance limitations with bind mounts.

**Optimization**:
```yaml
volumes:
  - .:/app:cached  # Add :cached for better read performance
```

Or use named volumes instead of bind mounts (loses hot reload).

### Permission Errors

```bash
# API container runs as non-root user
# Ensure tmp/ directory is writable
chmod -R 777 tmp/
```

---

## Resource Requirements

### Minimum System Requirements

- **CPU**: 2 cores
- **RAM**: 4 GB
- **Disk**: 10 GB free space
- **Docker**: 20.10+
- **Docker Compose**: v2.0+

### Container Resource Usage (Typical)

| Service | CPU | Memory | Disk |
|---------|-----|--------|------|
| API (dev) | 0.1-0.5 cores | 100-300 MB | Minimal |
| PostgreSQL | 0.1-0.3 cores | 50-100 MB | 100-500 MB |
| MongoDB | 0.1-0.3 cores | 100-200 MB | 100-500 MB |
| MinIO | 0.1-0.2 cores | 50-100 MB | Variable |
| Redis | 0.05-0.1 cores | 10-50 MB | 10-50 MB |

**Total**: ~1 GB RAM, ~1 GB disk (excluding application data)

---

## Production Deployment Checklist

Before deploying to production:

- [ ] Change all default passwords (PostgreSQL, MongoDB, MinIO, Redis)
- [ ] Set strong `JWT_SECRET` environment variable
- [ ] Enable SSL/TLS for all database connections
- [ ] Use `--profile production` to start production containers
- [ ] Configure proper backup strategy for volumes
- [ ] Set up monitoring and alerting
- [ ] Review and harden security group rules
- [ ] Implement log aggregation
- [ ] Configure proper DNS and load balancing
- [ ] Test disaster recovery procedures

---

## Additional Resources

- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [Air (Hot Reload) Configuration](https://github.com/cosmtrek/air)
- [Delve Debugger](https://github.com/go-delve/delve)
- [PostgreSQL Docker Image](https://hub.docker.com/_/postgres)
- [MongoDB Docker Image](https://hub.docker.com/_/mongo)
- [MinIO Documentation](https://min.io/docs/minio/container/index.html)
- [Redis Docker Image](https://hub.docker.com/_/redis)

---

## Changelog

| Date | Version | Changes |
|------|---------|---------|
| 2025-10-30 | 1.0.0 | Initial architecture documentation for Phase 6 |
