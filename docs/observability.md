# Observability & Monitoring Guide

**Project**: Modern Golang Project Template
**Last Updated**: 2025-10-30

## Overview

This project includes comprehensive observability features following the "Three Pillars of Observability":

1. **📝 Structured Logging** - Zerolog with request ID correlation
2. **📊 Metrics Collection** - Prometheus metrics for HTTP, gRPC, and business operations
3. **🔍 Distributed Tracing** - OpenTelemetry traces with multiple exporter support

All observability features are production-ready and can be enabled/configured via environment variables or configuration files.

## Table of Contents

- [Quick Start](#quick-start)
- [Structured Logging](#structured-logging)
- [Metrics Collection](#metrics-collection)
- [Distributed Tracing](#distributed-tracing)
- [Configuration](#configuration)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

---

## Quick Start

### View Logs

```bash
# Follow application logs
docker compose logs -f api

# View logs with request ID filtering (if using jq)
docker compose logs api | jq 'select(.request_id == "abc123")'

# View error logs only
docker compose logs api | jq 'select(.level == "error")'
```

### Access Metrics

```bash
# View Prometheus metrics
curl http://localhost:8080/metrics

# View specific metric
curl http://localhost:8080/metrics | grep http_requests_total

# Visualize with Prometheus (if running)
open http://localhost:9090
```

### View Traces

```bash
# Traces are exported based on configuration
# Default: stdout (visible in application logs)
# Production: Jaeger, Zipkin, or OTLP endpoint

# If using Jaeger:
open http://localhost:16686
```

---

## Structured Logging

### Features

✅ **Zero-allocation logging** with Zerolog
✅ **Request ID correlation** - Every log entry includes the request ID
✅ **Trace ID correlation** - Logs linked to distributed traces
✅ **User ID correlation** - Authenticated user IDs in logs
✅ **JSON output** for production, pretty console for development
✅ **Multiple log levels** - Debug, Info, Warn, Error, Fatal

### Configuration

```yaml
# config/config.yaml
log:
  level: info      # debug, info, warn, error, fatal
  format: json     # json (production) or console (development)
```

```bash
# Environment variables
LOG_LEVEL=debug
LOG_FORMAT=console
```

### Usage in Code

#### Context-Aware Logging (Recommended)

```go
// Automatically includes request_id, trace_id, user_id from context
s.logger.InfoCtx(ctx, "operation started")
s.logger.ErrorWithErrCtx(ctx, err, "operation failed")
```

#### Manual Field Addition

```go
// Add custom fields
s.logger.FromContext(ctx).
    WithField("user_id", userID).
    WithField("task_id", taskID).
    Info("task created")

// Multiple fields
s.logger.WithFields(map[string]interface{}{
    "email": email,
    "role": "admin",
}).Info("user logged in")
```

#### Log Levels

```go
s.logger.DebugCtx(ctx, "detailed debugging information")
s.logger.InfoCtx(ctx, "informational message")
s.logger.WarnCtx(ctx, "warning message")
s.logger.ErrorCtx(ctx, "error occurred")
s.logger.ErrorWithErrCtx(ctx, err, "error with context")
```

### Log Format

**Production (JSON)**:
```json
{
  "level": "info",
  "request_id": "abc123xyz",
  "trace_id": "4bf92f3577b34da6a3ce929d0e0e4736",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "method": "POST",
  "path": "/api/v1/tasks",
  "status": 201,
  "duration": 45.2,
  "timestamp": "2025-10-30T10:15:30Z",
  "message": "task created successfully"
}
```

**Development (Console)**:
```
10:15:30 INF task created successfully
    request_id=abc123xyz
    trace_id=4bf92f3577b34da6a3ce929d0e0e4736
    user_id=550e8400-e29b-41d4-a716-446655440000
    method=POST path=/api/v1/tasks status=201 duration=45.2ms
```

---

## Metrics Collection

### Available Metrics

#### HTTP Metrics

```prometheus
# Request count by method, path, and status
task_api_http_requests_total{method="POST",path="/api/v1/tasks",status="201"}

# Request duration histogram
task_api_http_request_duration_seconds{method="POST",path="/api/v1/tasks"}

# Request size histogram
task_api_http_request_size_bytes{method="POST",path="/api/v1/tasks"}

# Response size histogram
task_api_http_response_size_bytes{method="POST",path="/api/v1/tasks",status="201"}

# Active connections gauge
task_api_active_connections
```

#### gRPC Metrics

```prometheus
# gRPC request count
task_api_grpc_requests_total{method="/task.v1.TaskService/CreateTask",status="OK"}

# gRPC request duration
task_api_grpc_request_duration_seconds{method="/task.v1.TaskService/CreateTask"}
```

#### Business Metrics

```prometheus
# User registrations
task_api_users_registrations_total

# Task operations
task_api_tasks_created_total
task_api_tasks_completed_total

# Task counts by status
task_api_tasks_by_status{status="PENDING"}
task_api_tasks_by_status{status="IN_PROGRESS"}
task_api_tasks_by_status{status="COMPLETED"}

# Task counts by priority
task_api_tasks_by_priority{priority="HIGH"}

# File operations
task_api_files_uploads_total
task_api_files_downloads_total

# Storage usage
task_api_storage_usage_bytes
```

### Configuration

```yaml
# config/config.yaml
observability:
  metrics:
    enabled: true
    namespace: task_api  # Metric prefix
```

### Usage in Code

```go
// Record business events
s.metrics.IncrementUserRegistrations()
s.metrics.IncrementTaskCreations()
s.metrics.IncrementTaskCompletions()
s.metrics.IncrementFileUploads()
s.metrics.IncrementFileDownloads()

// Set gauge values
s.metrics.SetTasksByStatus("PENDING", 42)
s.metrics.SetTasksByPriority("HIGH", 15)
s.metrics.SetStorageUsage(1024000000) // bytes
```

### Querying Metrics

#### PromQL Examples

```promql
# Request rate (requests per second)
rate(task_api_http_requests_total[5m])

# Error rate
sum(rate(task_api_http_requests_total{status=~"5.."}[5m])) /
sum(rate(task_api_http_requests_total[5m]))

# 95th percentile latency
histogram_quantile(0.95,
  rate(task_api_http_request_duration_seconds_bucket[5m])
)

# Top 5 slowest endpoints
topk(5,
  histogram_quantile(0.95,
    rate(task_api_http_request_duration_seconds_bucket[5m])
  ) by (path)
)

# Active users (registrations in last hour)
increase(task_api_users_registrations_total[1h])
```

### Prometheus Integration

**Add to prometheus.yml**:
```yaml
scrape_configs:
  - job_name: 'task-api'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
    scrape_interval: 15s
```

### Grafana Dashboards

Example dashboard panels:

1. **Request Rate**: `rate(task_api_http_requests_total[5m])`
2. **Error Rate**: Error rate query above
3. **Latency (p50, p95, p99)**: Histogram quantiles
4. **Active Connections**: `task_api_active_connections`
5. **Business KPIs**: User registrations, task completions

---

## Distributed Tracing

### Features

✅ **Automatic HTTP/gRPC tracing** via middleware
✅ **Service-level spans** for business operations
✅ **Repository tracing** for database calls
✅ **Storage tracing** for file operations
✅ **Context propagation** across service boundaries
✅ **Multiple exporters** - Stdout, Jaeger, Zipkin, OTLP

### Configuration

```yaml
# config/config.yaml
observability:
  service_name: golang-basic-project-structure
  tracing:
    enabled: true
    exporter_type: stdout  # stdout, jaeger, zipkin, otlp
    endpoint: ""           # Required for jaeger/zipkin/otlp
    sample_rate: 1.0       # 0.0 to 1.0 (1.0 = 100% sampling)
```

**Environment Variables**:
```bash
OBSERVABILITY_TRACING_ENABLED=true
OBSERVABILITY_TRACING_EXPORTER_TYPE=jaeger
OBSERVABILITY_TRACING_ENDPOINT=http://jaeger:14268/api/traces
OBSERVABILITY_TRACING_SAMPLE_RATE=0.1  # 10% sampling in production
```

### Exporter Configuration

#### Stdout (Development)

```yaml
tracing:
  exporter_type: stdout
  endpoint: ""
```

Traces will appear in application logs with pretty printing.

#### Jaeger (Production)

```yaml
tracing:
  exporter_type: jaeger
  endpoint: http://jaeger:14268/api/traces
```

**Docker Compose**:
```yaml
services:
  jaeger:
    image: jaegertracing/all-in-one:latest
    ports:
      - "16686:16686"  # UI
      - "14268:14268"  # HTTP collector
```

#### OTLP (OpenTelemetry Collector)

```yaml
tracing:
  exporter_type: otlp
  endpoint: http://otel-collector:4318
```

### Usage in Code

#### Automatic Tracing (HTTP/gRPC)

Middleware automatically creates spans for all HTTP and gRPC requests. No code changes needed!

#### Manual Service-Level Spans

```go
// Start an operation span
ctx, span := s.tracer.StartOperation(ctx, "UserService.Register")
defer span.End()

// Add attributes to span
middleware.AddAttribute(ctx, "user.email", email)
middleware.AddAttribute(ctx, "user.id", userID)

// Record events
middleware.AddEvent(ctx, "validation.completed",
    attribute.Bool("success", true))

// Record errors
if err != nil {
    middleware.RecordError(ctx, err)
}
```

#### Repository Call Tracing

```go
// Trace database calls
err := s.tracer.TraceRepositoryCall(ctx, "UserRepository", "Create", func(ctx context.Context) error {
    return s.userRepo.Create(ctx, user)
})
```

#### Storage Call Tracing

```go
// Trace file operations
err := s.tracer.TraceStorageCall(ctx, "Upload", fileKey, func(ctx context.Context) error {
    return s.storage.Upload(ctx, fileKey, data, mimeType)
})
```

#### External Service Tracing

```go
// Trace external API calls
err := s.tracer.TraceExternalCall(ctx, "PaymentService", "Charge", func(ctx context.Context) error {
    return s.paymentClient.Charge(ctx, amount)
})
```

### Trace Structure

A typical request trace includes:

```
Span: POST /api/v1/tasks (HTTP Request)
├── Span: AuthMiddleware.Authenticate
├── Span: TaskService.CreateTask
│   ├── Span: TaskRepository.Create (Database)
│   ├── Span: storage.Upload (File Upload)
│   └── Span: EventPublisher.Publish
└── Span: MetricsMiddleware.RecordMetrics
```

### Sampling Strategies

```yaml
# Development: Sample everything
sample_rate: 1.0

# Staging: Sample 50%
sample_rate: 0.5

# Production: Sample 10% (high traffic)
sample_rate: 0.1

# Production: Sample 100% (low traffic)
sample_rate: 1.0
```

---

## Configuration

### Complete Configuration Example

```yaml
# config/config.yaml
log:
  level: info
  format: json

observability:
  service_name: golang-basic-project-structure

  metrics:
    enabled: true
    namespace: task_api

  tracing:
    enabled: true
    exporter_type: jaeger
    endpoint: http://jaeger:14268/api/traces
    sample_rate: 0.1
```

### Environment Variable Overrides

All configuration can be overridden via environment variables:

```bash
# Logging
export LOG_LEVEL=debug
export LOG_FORMAT=console

# Metrics
export OBSERVABILITY_METRICS_ENABLED=true
export OBSERVABILITY_METRICS_NAMESPACE=task_api

# Tracing
export OBSERVABILITY_TRACING_ENABLED=true
export OBSERVABILITY_TRACING_EXPORTER_TYPE=stdout
export OBSERVABILITY_TRACING_SAMPLE_RATE=1.0
```

---

## Best Practices

### Logging

✅ **Use context-aware logging** - Always use `*Ctx()` methods
✅ **Log at appropriate levels** - Info for normal flow, Error for failures
✅ **Include relevant context** - User IDs, resource IDs, operation details
✅ **Don't log sensitive data** - Passwords, tokens, PII
✅ **Use structured fields** - Better than string interpolation
❌ **Don't log in hot paths** - Use DEBUG level or skip entirely
❌ **Avoid log spam** - Batch or sample high-frequency logs

### Metrics

✅ **Use counters for totals** - Requests, errors, events
✅ **Use gauges for snapshots** - Active connections, queue depth
✅ **Use histograms for distributions** - Latency, request size
✅ **Keep cardinality low** - Avoid high-cardinality labels (user IDs)
✅ **Name metrics consistently** - `<namespace>_<subsystem>_<name>_<unit>`
❌ **Don't create unbounded metrics** - Limit label combinations
❌ **Avoid gauge misuse** - Don't use for values that only increase

### Tracing

✅ **Trace critical paths** - Authentication, database, external calls
✅ **Add meaningful attributes** - User IDs, query parameters, results
✅ **Record errors explicitly** - Use `RecordError()` for failures
✅ **Sample appropriately** - 100% in dev, 1-10% in production
✅ **Propagate context** - Pass `ctx` through all function calls
❌ **Don't over-trace** - Skip trivial operations
❌ **Don't trace in tight loops** - Causes performance issues

---

## Troubleshooting

### No Logs Appearing

**Check log level**:
```bash
# Set to debug temporarily
export LOG_LEVEL=debug
```

**Check log format**:
```bash
# Use console format for readability
export LOG_FORMAT=console
```

### Metrics Not Exported

**Verify metrics endpoint**:
```bash
curl http://localhost:8080/metrics
```

**Check configuration**:
```yaml
observability:
  metrics:
    enabled: true  # Must be true
```

### Traces Not Appearing

**Check exporter configuration**:
```yaml
tracing:
  enabled: true
  exporter_type: stdout  # Start with stdout for debugging
```

**Verify sample rate**:
```yaml
tracing:
  sample_rate: 1.0  # 100% sampling for testing
```

**Check Jaeger connectivity** (if using Jaeger):
```bash
curl http://jaeger:14268/api/traces
```

### High Memory Usage

**Reduce log verbosity**:
```yaml
log:
  level: warn  # Only warnings and errors
```

**Lower sample rate**:
```yaml
tracing:
  sample_rate: 0.01  # 1% sampling
```

**Increase batch size** (advanced):
Modify exporter configuration to batch more spans before exporting.

---

## Integration Examples

### Full Request Flow Example

```go
// 1. HTTP middleware adds request ID and creates HTTP span
// 2. Logging middleware logs request with request ID
// 3. Metrics middleware records request metrics

// 4. Handler receives request
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    // 5. Service creates business operation span
    task, err := h.taskService.Create(ctx, req)
    if err != nil {
        // 6. Error logged with request ID
        h.logger.ErrorWithErrCtx(ctx, err, "failed to create task")
        // 7. Error recorded in trace
        middleware.RecordError(ctx, err)
        return
    }

    // 8. Success logged
    h.logger.InfoCtx(ctx, "task created successfully")
    // 9. Metric incremented
    h.metrics.IncrementTaskCreations()
}
```

### Service Layer Pattern

```go
func (s *UserService) Register(ctx context.Context, email, name, password string) (*model.User, error) {
    // Create service-level span
    ctx, span := s.tracer.StartOperation(ctx, "UserService.Register")
    defer span.End()

    // Log operation start
    s.logger.InfoCtx(ctx, "starting user registration")

    // Trace repository call
    err := s.tracer.TraceRepositoryCall(ctx, "UserRepository", "Create", func(ctx context.Context) error {
        return s.userRepo.Create(ctx, user)
    })

    if err != nil {
        // Log error with context
        s.logger.ErrorWithErrCtx(ctx, err, "failed to create user")
        // Record in trace
        middleware.RecordError(ctx, err)
        return nil, err
    }

    // Record business metric
    s.metrics.IncrementUserRegistrations()

    // Log success with additional fields
    s.logger.FromContext(ctx).
        WithField("user_id", user.ID.String()).
        Info("user registered successfully")

    return user, nil
}
```

---

## Production Deployment

### Recommended Stack

- **Logs**: Centralized logging with ELK (Elasticsearch, Logstash, Kibana) or Loki
- **Metrics**: Prometheus + Grafana
- **Tracing**: Jaeger or Honeycomb
- **Alerting**: Prometheus Alertmanager or PagerDuty

### Production Configuration

```yaml
log:
  level: info
  format: json

observability:
  service_name: task-api-prod

  metrics:
    enabled: true
    namespace: task_api

  tracing:
    enabled: true
    exporter_type: otlp
    endpoint: https://otel-collector.prod.example.com:4318
    sample_rate: 0.05  # 5% sampling
```

### Monitoring Alerts

Example Prometheus alerts:

```yaml
groups:
  - name: task-api
    rules:
      - alert: HighErrorRate
        expr: sum(rate(task_api_http_requests_total{status=~"5.."}[5m])) / sum(rate(task_api_http_requests_total[5m])) > 0.05
        for: 5m
        annotations:
          summary: "High error rate detected"

      - alert: HighLatency
        expr: histogram_quantile(0.95, rate(task_api_http_request_duration_seconds_bucket[5m])) > 1.0
        for: 5m
        annotations:
          summary: "95th percentile latency > 1s"

      - alert: ServiceDown
        expr: up{job="task-api"} == 0
        for: 1m
        annotations:
          summary: "Task API is down"
```

---

## Summary

This Go project template provides **production-ready observability** out of the box:

- ✅ **Structured logging** with automatic request/trace correlation
- ✅ **Comprehensive metrics** for HTTP, gRPC, and business operations
- ✅ **Distributed tracing** with multiple exporter options
- ✅ **Easy configuration** via YAML or environment variables
- ✅ **Best practices** demonstrated in code examples

**Next Steps**:
1. Configure your preferred observability backend (Jaeger, Prometheus, etc.)
2. Set up dashboards and alerts based on your SLAs
3. Apply the observability patterns to your specific business logic
4. Monitor and iterate based on production insights

For questions or issues, refer to the [Development Guide](./development.md) or [Architecture Documentation](./architecture.md).
