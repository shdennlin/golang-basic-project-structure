package middleware

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// MetricsMiddleware provides Prometheus metrics collection
type MetricsMiddleware struct {
	// HTTP metrics
	httpRequestsTotal   *prometheus.CounterVec
	httpRequestDuration *prometheus.HistogramVec
	httpRequestSize     *prometheus.HistogramVec
	httpResponseSize    *prometheus.HistogramVec

	// gRPC metrics
	grpcRequestsTotal   *prometheus.CounterVec
	grpcRequestDuration *prometheus.HistogramVec

	// Business metrics
	activeConnections prometheus.Gauge
}

// NewMetricsMiddleware creates a new MetricsMiddleware with Prometheus metrics
func NewMetricsMiddleware(namespace string) *MetricsMiddleware {
	m := &MetricsMiddleware{
		// HTTP metrics
		httpRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "http",
				Name:      "requests_total",
				Help:      "Total number of HTTP requests",
			},
			[]string{"method", "path", "status"},
		),
		httpRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: "http",
				Name:      "request_duration_seconds",
				Help:      "HTTP request duration in seconds",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"method", "path"},
		),
		httpRequestSize: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: "http",
				Name:      "request_size_bytes",
				Help:      "HTTP request size in bytes",
				Buckets:   prometheus.ExponentialBuckets(100, 10, 7), // 100B to 10MB
			},
			[]string{"method", "path"},
		),
		httpResponseSize: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: "http",
				Name:      "response_size_bytes",
				Help:      "HTTP response size in bytes",
				Buckets:   prometheus.ExponentialBuckets(100, 10, 7), // 100B to 10MB
			},
			[]string{"method", "path", "status"},
		),

		// gRPC metrics
		grpcRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "grpc",
				Name:      "requests_total",
				Help:      "Total number of gRPC requests",
			},
			[]string{"method", "status"},
		),
		grpcRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: "grpc",
				Name:      "request_duration_seconds",
				Help:      "gRPC request duration in seconds",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"method"},
		),

		// Business metrics
		activeConnections: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "active_connections",
				Help:      "Number of active connections",
			},
		),
	}

	return m
}

// HTTP returns an HTTP middleware handler
func (m *MetricsMiddleware) HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Track active connections
		m.activeConnections.Inc()
		defer m.activeConnections.Dec()

		// Record request size
		if r.ContentLength > 0 {
			m.httpRequestSize.WithLabelValues(r.Method, r.URL.Path).Observe(float64(r.ContentLength))
		}

		// Wrap response writer to capture status code and response size
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Call next handler
		next.ServeHTTP(wrapped, r)

		// Record metrics
		duration := time.Since(start).Seconds()
		statusCode := strconv.Itoa(wrapped.statusCode)

		m.httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, statusCode).Inc()
		m.httpRequestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
		m.httpResponseSize.WithLabelValues(r.Method, r.URL.Path, statusCode).Observe(float64(wrapped.bytesWritten))
	})
}

// HTTPFunc returns an HTTP middleware function
func (m *MetricsMiddleware) HTTPFunc(next http.HandlerFunc) http.HandlerFunc {
	return m.HTTP(next).ServeHTTP
}

// responseWriter wraps http.ResponseWriter to capture status code and response size
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

// Write captures the response size
func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.bytesWritten += n
	return n, err
}

// GRPCUnary returns a gRPC unary server interceptor
func (m *MetricsMiddleware) GRPCUnary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Track active connections
		m.activeConnections.Inc()
		defer m.activeConnections.Dec()

		// Call handler
		resp, err := handler(ctx, req)

		// Record metrics
		duration := time.Since(start).Seconds()
		statusCode := status.Code(err).String()

		m.grpcRequestsTotal.WithLabelValues(info.FullMethod, statusCode).Inc()
		m.grpcRequestDuration.WithLabelValues(info.FullMethod).Observe(duration)

		return resp, err
	}
}

// GRPCStream returns a gRPC stream server interceptor
func (m *MetricsMiddleware) GRPCStream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()

		// Track active connections
		m.activeConnections.Inc()
		defer m.activeConnections.Dec()

		// Call handler
		err := handler(srv, ss)

		// Record metrics
		duration := time.Since(start).Seconds()
		statusCode := status.Code(err).String()

		m.grpcRequestsTotal.WithLabelValues(info.FullMethod, statusCode).Inc()
		m.grpcRequestDuration.WithLabelValues(info.FullMethod).Observe(duration)

		return err
	}
}

// RecordBusinessMetric records a custom business metric
func (m *MetricsMiddleware) RecordBusinessMetric(name string, value float64, labels map[string]string) {
	// This is a placeholder for custom business metrics
	// In practice, you would create specific metrics for your business needs
	// For example:
	// - User registrations
	// - Task completions
	// - File uploads
	// - etc.
}

// GetActiveConnections returns the current number of active connections
func (m *MetricsMiddleware) GetActiveConnections() float64 {
	return 0 // Placeholder - would need to implement metric reading
}

// MetricsCollector provides additional metric collection capabilities
type MetricsCollector struct {
	namespace string

	// Custom business metrics
	userRegistrations prometheus.Counter
	taskCreations     prometheus.Counter
	taskCompletions   prometheus.Counter
	fileUploads       prometheus.Counter
	fileDownloads     prometheus.Counter

	// Task metrics by status
	tasksByStatus *prometheus.GaugeVec

	// Task metrics by priority
	tasksByPriority *prometheus.GaugeVec

	// Storage metrics
	storageUsageBytes prometheus.Gauge
}

// NewMetricsCollector creates a new MetricsCollector for business metrics
func NewMetricsCollector(namespace string) *MetricsCollector {
	return &MetricsCollector{
		namespace: namespace,

		userRegistrations: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "users",
				Name:      "registrations_total",
				Help:      "Total number of user registrations",
			},
		),

		taskCreations: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "tasks",
				Name:      "created_total",
				Help:      "Total number of tasks created",
			},
		),

		taskCompletions: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "tasks",
				Name:      "completed_total",
				Help:      "Total number of tasks completed",
			},
		),

		fileUploads: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "files",
				Name:      "uploads_total",
				Help:      "Total number of file uploads",
			},
		),

		fileDownloads: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "files",
				Name:      "downloads_total",
				Help:      "Total number of file downloads",
			},
		),

		tasksByStatus: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: "tasks",
				Name:      "by_status",
				Help:      "Number of tasks by status",
			},
			[]string{"status"},
		),

		tasksByPriority: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: "tasks",
				Name:      "by_priority",
				Help:      "Number of tasks by priority",
			},
			[]string{"priority"},
		),

		storageUsageBytes: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: "storage",
				Name:      "usage_bytes",
				Help:      "Total storage usage in bytes",
			},
		),
	}
}

// IncrementUserRegistrations increments the user registrations counter
func (c *MetricsCollector) IncrementUserRegistrations() {
	c.userRegistrations.Inc()
}

// IncrementTaskCreations increments the task creations counter
func (c *MetricsCollector) IncrementTaskCreations() {
	c.taskCreations.Inc()
}

// IncrementTaskCompletions increments the task completions counter
func (c *MetricsCollector) IncrementTaskCompletions() {
	c.taskCompletions.Inc()
}

// IncrementFileUploads increments the file uploads counter
func (c *MetricsCollector) IncrementFileUploads() {
	c.fileUploads.Inc()
}

// IncrementFileDownloads increments the file downloads counter
func (c *MetricsCollector) IncrementFileDownloads() {
	c.fileDownloads.Inc()
}

// SetTasksByStatus sets the number of tasks for a specific status
func (c *MetricsCollector) SetTasksByStatus(status string, count int) {
	c.tasksByStatus.WithLabelValues(status).Set(float64(count))
}

// SetTasksByPriority sets the number of tasks for a specific priority
func (c *MetricsCollector) SetTasksByPriority(priority string, count int) {
	c.tasksByPriority.WithLabelValues(priority).Set(float64(count))
}

// SetStorageUsage sets the total storage usage in bytes
func (c *MetricsCollector) SetStorageUsage(bytes int64) {
	c.storageUsageBytes.Set(float64(bytes))
}
