package middleware

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RecoveryMiddleware provides panic recovery with structured logging
type RecoveryMiddleware struct {
	logger *zerolog.Logger
}

// NewRecoveryMiddleware creates a new RecoveryMiddleware
func NewRecoveryMiddleware(logger *zerolog.Logger) *RecoveryMiddleware {
	return &RecoveryMiddleware{
		logger: logger,
	}
}

// HTTP returns an HTTP middleware handler
func (m *RecoveryMiddleware) HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Capture stack trace
				stack := debug.Stack()

				// Log the panic with structured information
				m.logger.Error().
					Str("method", r.Method).
					Str("path", r.URL.Path).
					Str("remote_addr", r.RemoteAddr).
					Str("user_agent", r.UserAgent()).
					Interface("panic", err).
					Bytes("stack", stack).
					Msg("Panic recovered in HTTP handler")

				// Send error response
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// HTTPFunc returns an HTTP middleware function
func (m *RecoveryMiddleware) HTTPFunc(next http.HandlerFunc) http.HandlerFunc {
	return m.HTTP(next).ServeHTTP
}

// GRPCUnary returns a gRPC unary server interceptor
func (m *RecoveryMiddleware) GRPCUnary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				// Capture stack trace
				stack := debug.Stack()

				// Log the panic with structured information
				m.logger.Error().
					Str("method", info.FullMethod).
					Interface("panic", r).
					Bytes("stack", stack).
					Msg("Panic recovered in gRPC unary handler")

				// Return gRPC error
				err = status.Errorf(codes.Internal, "Internal server error: %v", r)
			}
		}()

		return handler(ctx, req)
	}
}

// GRPCStream returns a gRPC stream server interceptor
func (m *RecoveryMiddleware) GRPCStream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) (err error) {
		defer func() {
			if r := recover(); r != nil {
				// Capture stack trace
				stack := debug.Stack()

				// Log the panic with structured information
				m.logger.Error().
					Str("method", info.FullMethod).
					Bool("is_client_stream", info.IsClientStream).
					Bool("is_server_stream", info.IsServerStream).
					Interface("panic", r).
					Bytes("stack", stack).
					Msg("Panic recovered in gRPC stream handler")

				// Return gRPC error
				err = status.Errorf(codes.Internal, "Internal server error: %v", r)
			}
		}()

		return handler(srv, ss)
	}
}

// RecoveryHandler is a function type for custom recovery handling
type RecoveryHandler func(ctx context.Context, panicValue interface{}, stack []byte)

// CustomRecoveryMiddleware provides panic recovery with custom handling
type CustomRecoveryMiddleware struct {
	logger  *zerolog.Logger
	handler RecoveryHandler
}

// NewCustomRecoveryMiddleware creates a new CustomRecoveryMiddleware with custom handler
func NewCustomRecoveryMiddleware(logger *zerolog.Logger, handler RecoveryHandler) *CustomRecoveryMiddleware {
	return &CustomRecoveryMiddleware{
		logger:  logger,
		handler: handler,
	}
}

// HTTP returns an HTTP middleware handler with custom recovery handling
func (m *CustomRecoveryMiddleware) HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Capture stack trace
				stack := debug.Stack()

				// Log the panic
				m.logger.Error().
					Str("method", r.Method).
					Str("path", r.URL.Path).
					Str("remote_addr", r.RemoteAddr).
					Interface("panic", err).
					Bytes("stack", stack).
					Msg("Panic recovered in HTTP handler")

				// Call custom handler
				if m.handler != nil {
					m.handler(r.Context(), err, stack)
				}

				// Send error response
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// SafeExecution provides safe execution of functions with panic recovery
type SafeExecution struct {
	logger *zerolog.Logger
}

// NewSafeExecution creates a new SafeExecution helper
func NewSafeExecution(logger *zerolog.Logger) *SafeExecution {
	return &SafeExecution{
		logger: logger,
	}
}

// Execute executes a function with panic recovery
func (s *SafeExecution) Execute(ctx context.Context, name string, fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			stack := debug.Stack()

			s.logger.Error().
				Str("operation", name).
				Interface("panic", r).
				Bytes("stack", stack).
				Msg("Panic recovered during operation execution")

			err = fmt.Errorf("panic during %s: %v", name, r)
		}
	}()

	return fn()
}

// ExecuteWithResult executes a function with panic recovery and returns a result
func (s *SafeExecution) ExecuteWithResult(ctx context.Context, name string, fn func() (interface{}, error)) (result interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			stack := debug.Stack()

			s.logger.Error().
				Str("operation", name).
				Interface("panic", r).
				Bytes("stack", stack).
				Msg("Panic recovered during operation execution")

			result = nil
			err = fmt.Errorf("panic during %s: %v", name, r)
		}
	}()

	return fn()
}

// AsyncExecute executes a function in a goroutine with panic recovery
func (s *SafeExecution) AsyncExecute(ctx context.Context, name string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				stack := debug.Stack()

				s.logger.Error().
					Str("operation", name).
					Interface("panic", r).
					Bytes("stack", stack).
					Msg("Panic recovered during async operation")
			}
		}()

		fn()
	}()
}

// RecoveryStats tracks panic statistics
type RecoveryStats struct {
	totalPanics    int
	panicsByRoute  map[string]int
	panicsByMethod map[string]int
}

// NewRecoveryStats creates a new RecoveryStats tracker
func NewRecoveryStats() *RecoveryStats {
	return &RecoveryStats{
		panicsByRoute:  make(map[string]int),
		panicsByMethod: make(map[string]int),
	}
}

// RecordPanic records a panic occurrence
func (s *RecoveryStats) RecordPanic(route, method string) {
	s.totalPanics++
	s.panicsByRoute[route]++
	s.panicsByMethod[method]++
}

// GetTotalPanics returns the total number of panics
func (s *RecoveryStats) GetTotalPanics() int {
	return s.totalPanics
}

// GetPanicsByRoute returns panics grouped by route
func (s *RecoveryStats) GetPanicsByRoute() map[string]int {
	result := make(map[string]int)
	for k, v := range s.panicsByRoute {
		result[k] = v
	}
	return result
}

// GetPanicsByMethod returns panics grouped by HTTP method
func (s *RecoveryStats) GetPanicsByMethod() map[string]int {
	result := make(map[string]int)
	for k, v := range s.panicsByMethod {
		result[k] = v
	}
	return result
}

// RecoveryMiddlewareWithStats provides panic recovery with statistics tracking
type RecoveryMiddlewareWithStats struct {
	logger *zerolog.Logger
	stats  *RecoveryStats
}

// NewRecoveryMiddlewareWithStats creates a new RecoveryMiddleware with statistics tracking
func NewRecoveryMiddlewareWithStats(logger *zerolog.Logger) *RecoveryMiddlewareWithStats {
	return &RecoveryMiddlewareWithStats{
		logger: logger,
		stats:  NewRecoveryStats(),
	}
}

// HTTP returns an HTTP middleware handler with statistics tracking
func (m *RecoveryMiddlewareWithStats) HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Capture stack trace
				stack := debug.Stack()

				// Record statistics
				m.stats.RecordPanic(r.URL.Path, r.Method)

				// Log the panic
				m.logger.Error().
					Str("method", r.Method).
					Str("path", r.URL.Path).
					Str("remote_addr", r.RemoteAddr).
					Int("total_panics", m.stats.GetTotalPanics()).
					Interface("panic", err).
					Bytes("stack", stack).
					Msg("Panic recovered in HTTP handler")

				// Send error response
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// GetStats returns the recovery statistics
func (m *RecoveryMiddlewareWithStats) GetStats() *RecoveryStats {
	return m.stats
}

// PanicDetector provides methods to detect potential panic conditions
type PanicDetector struct {
	logger *zerolog.Logger
}

// NewPanicDetector creates a new PanicDetector
func NewPanicDetector(logger *zerolog.Logger) *PanicDetector {
	return &PanicDetector{
		logger: logger,
	}
}

// CheckNilPointer logs a warning if a pointer is nil
func (d *PanicDetector) CheckNilPointer(ctx context.Context, name string, ptr interface{}) bool {
	if ptr == nil {
		d.logger.Warn().
			Str("pointer", name).
			Msg("Nil pointer detected - potential panic risk")
		return true
	}
	return false
}

// CheckSliceBounds logs a warning if slice access is out of bounds
func (d *PanicDetector) CheckSliceBounds(ctx context.Context, sliceName string, index, length int) bool {
	if index < 0 || index >= length {
		d.logger.Warn().
			Str("slice", sliceName).
			Int("index", index).
			Int("length", length).
			Msg("Slice bounds violation detected - potential panic risk")
		return true
	}
	return false
}

// CheckMapKey logs a warning if a map key doesn't exist
func (d *PanicDetector) CheckMapKey(ctx context.Context, mapName, key string, exists bool) bool {
	if !exists {
		d.logger.Warn().
			Str("map", mapName).
			Str("key", key).
			Msg("Map key not found - potential panic risk")
		return true
	}
	return false
}
