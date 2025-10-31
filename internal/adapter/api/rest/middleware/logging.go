package middleware

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
)

// LoggingMiddleware provides structured logging middleware for Chi router
type LoggingMiddleware struct {
	logger *zerolog.Logger
}

// NewLoggingMiddleware creates a new LoggingMiddleware
func NewLoggingMiddleware(logger *zerolog.Logger) *LoggingMiddleware {
	return &LoggingMiddleware{
		logger: logger,
	}
}

// Handler returns the middleware handler function
func (m *LoggingMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap ResponseWriter to capture status code
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		// Process request
		next.ServeHTTP(ww, r)

		// Log request details
		duration := time.Since(start)

		logEvent := m.logger.Info()

		// Add request details
		logEvent = logEvent.
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("remote_addr", r.RemoteAddr).
			Str("user_agent", r.UserAgent()).
			Int("status", ww.Status()).
			Int("bytes", ww.BytesWritten()).
			Dur("duration", duration)

		// Add request ID if present
		if reqID := middleware.GetReqID(r.Context()); reqID != "" {
			logEvent = logEvent.Str("request_id", reqID)
		}

		// Add user ID from context if authenticated
		if userID := r.Context().Value("user_id"); userID != nil {
			logEvent = logEvent.Str("user_id", userID.(string))
		}

		// Log query parameters if present
		if query := r.URL.RawQuery; query != "" {
			logEvent = logEvent.Str("query", query)
		}

		// Color code by status
		if ww.Status() >= 500 {
			logEvent = m.logger.Error().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", ww.Status()).
				Dur("duration", duration)
		} else if ww.Status() >= 400 {
			logEvent = m.logger.Warn().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", ww.Status()).
				Dur("duration", duration)
		}

		logEvent.Msg("HTTP request")
	})
}
