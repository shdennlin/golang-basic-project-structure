package logger

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Logger wraps zerolog.Logger with additional functionality
type Logger struct {
	logger zerolog.Logger
}

// New creates a new logger instance
func New(level, format string) *Logger {
	// Parse log level
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(logLevel)

	// Configure output based on format
	var output io.Writer
	if format == "console" {
		// Pretty console output for development
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
			NoColor:    false,
		}
	} else {
		// JSON output for production
		output = os.Stdout
	}

	// Create logger
	logger := zerolog.New(output).
		With().
		Timestamp().
		Caller().
		Logger()

	return &Logger{logger: logger}
}

// With creates a child logger with additional fields
func (l *Logger) With() zerolog.Context {
	return l.logger.With()
}

// Debug logs a debug message
func (l *Logger) Debug(msg string) {
	l.logger.Debug().Msg(msg)
}

// Debugf logs a formatted debug message
func (l *Logger) Debugf(format string, v ...interface{}) {
	l.logger.Debug().Msgf(format, v...)
}

// Info logs an info message
func (l *Logger) Info(msg string) {
	l.logger.Info().Msg(msg)
}

// Infof logs a formatted info message
func (l *Logger) Infof(format string, v ...interface{}) {
	l.logger.Info().Msgf(format, v...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string) {
	l.logger.Warn().Msg(msg)
}

// Warnf logs a formatted warning message
func (l *Logger) Warnf(format string, v ...interface{}) {
	l.logger.Warn().Msgf(format, v...)
}

// Error logs an error message
func (l *Logger) Error(msg string) {
	l.logger.Error().Msg(msg)
}

// Errorf logs a formatted error message
func (l *Logger) Errorf(format string, v ...interface{}) {
	l.logger.Error().Msgf(format, v...)
}

// ErrorWithErr logs an error with the error object
func (l *Logger) ErrorWithErr(err error, msg string) {
	l.logger.Error().Err(err).Msg(msg)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string) {
	l.logger.Fatal().Msg(msg)
}

// Fatalf logs a formatted fatal message and exits
func (l *Logger) Fatalf(format string, v ...interface{}) {
	l.logger.Fatal().Msgf(format, v...)
}

// FatalWithErr logs a fatal message with error and exits
func (l *Logger) FatalWithErr(err error, msg string) {
	l.logger.Fatal().Err(err).Msg(msg)
}

// WithField adds a single field to the logger context
func (l *Logger) WithField(key string, value interface{}) *Logger {
	newLogger := l.logger.With().Interface(key, value).Logger()
	return &Logger{logger: newLogger}
}

// WithFields adds multiple fields to the logger context
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	newLogger := l.logger.With().Fields(fields).Logger()
	return &Logger{logger: newLogger}
}

// WithError adds an error to the logger context
func (l *Logger) WithError(err error) *Logger {
	newLogger := l.logger.With().Err(err).Logger()
	return &Logger{logger: newLogger}
}

// WithContext adds context to the logger
func (l *Logger) WithContext(ctx context.Context) *Logger {
	newLogger := l.logger.With().Ctx(ctx).Logger()
	return &Logger{logger: newLogger}
}

// WithRequestID adds a request ID to the logger context
func (l *Logger) WithRequestID(requestID string) *Logger {
	newLogger := l.logger.With().Str("request_id", requestID).Logger()
	return &Logger{logger: newLogger}
}

// WithUserID adds a user ID to the logger context
func (l *Logger) WithUserID(userID string) *Logger {
	newLogger := l.logger.With().Str("user_id", userID).Logger()
	return &Logger{logger: newLogger}
}

// WithTraceID adds a trace ID to the logger context
func (l *Logger) WithTraceID(traceID string) *Logger {
	newLogger := l.logger.With().Str("trace_id", traceID).Logger()
	return &Logger{logger: newLogger}
}

// GetZerolog returns the underlying zerolog.Logger
func (l *Logger) GetZerolog() zerolog.Logger {
	return l.logger
}

// Event returns a new zerolog.Event for advanced logging
func (l *Logger) Event(level zerolog.Level) *zerolog.Event {
	return l.logger.WithLevel(level)
}

// FromContext extracts logger from context with request-specific fields
// If no logger exists in context, returns the base logger with context fields
func (l *Logger) FromContext(ctx context.Context) *Logger {
	// Start with a new logger based on current logger
	newLogger := l.logger

	// Add request ID from context if present
	if reqID, ok := ctx.Value("request_id").(string); ok && reqID != "" {
		newLogger = newLogger.With().Str("request_id", reqID).Logger()
	}

	// Add trace ID from context if present (OpenTelemetry)
	if traceID, ok := ctx.Value("trace_id").(string); ok && traceID != "" {
		newLogger = newLogger.With().Str("trace_id", traceID).Logger()
	}

	// Add user ID from context if present (from authentication)
	if userID, ok := ctx.Value("user_id").(string); ok && userID != "" {
		newLogger = newLogger.With().Str("user_id", userID).Logger()
	}

	return &Logger{logger: newLogger}
}

// DebugCtx logs a debug message with context fields
func (l *Logger) DebugCtx(ctx context.Context, msg string) {
	l.FromContext(ctx).logger.Debug().Msg(msg)
}

// InfoCtx logs an info message with context fields
func (l *Logger) InfoCtx(ctx context.Context, msg string) {
	l.FromContext(ctx).logger.Info().Msg(msg)
}

// WarnCtx logs a warning message with context fields
func (l *Logger) WarnCtx(ctx context.Context, msg string) {
	l.FromContext(ctx).logger.Warn().Msg(msg)
}

// ErrorCtx logs an error message with context fields
func (l *Logger) ErrorCtx(ctx context.Context, msg string) {
	l.FromContext(ctx).logger.Error().Msg(msg)
}

// ErrorWithErrCtx logs an error with the error object and context fields
func (l *Logger) ErrorWithErrCtx(ctx context.Context, err error, msg string) {
	l.FromContext(ctx).logger.Error().Err(err).Msg(msg)
}
