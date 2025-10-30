package interceptor

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor handles structured logging for gRPC requests
type LoggingInterceptor struct {
	logger *zerolog.Logger
}

// NewLoggingInterceptor creates a new LoggingInterceptor
func NewLoggingInterceptor(logger *zerolog.Logger) *LoggingInterceptor {
	return &LoggingInterceptor{
		logger: logger,
	}
}

// Unary returns a unary server interceptor for logging
func (i *LoggingInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		// Extract user ID from context if available
		userID, _ := ctx.Value("user_id").(string)

		// Call the handler
		resp, err := handler(ctx, req)

		// Calculate duration
		duration := time.Since(start)

		// Determine log level and status code
		code := codes.OK
		if err != nil {
			if st, ok := status.FromError(err); ok {
				code = st.Code()
			} else {
				code = codes.Unknown
			}
		}

		// Log the request
		logEvent := i.logger.Info()

		if code != codes.OK {
			logEvent = i.logger.Warn()
		}

		if userID != "" {
			logEvent = logEvent.Str("user_id", userID)
		}

		logEvent.
			Str("method", info.FullMethod).
			Str("grpc_code", code.String()).
			Dur("duration", duration).
			Msg("gRPC request")

		if err != nil {
			i.logger.Error().
				Err(err).
				Str("method", info.FullMethod).
				Str("grpc_code", code.String()).
				Msg("gRPC request failed")
		}

		return resp, err
	}
}

// Stream returns a stream server interceptor for logging
func (i *LoggingInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()

		// Extract user ID from context if available
		ctx := ss.Context()
		userID, _ := ctx.Value("user_id").(string)

		// Call the handler
		err := handler(srv, ss)

		// Calculate duration
		duration := time.Since(start)

		// Determine log level and status code
		code := codes.OK
		if err != nil {
			if st, ok := status.FromError(err); ok {
				code = st.Code()
			} else {
				code = codes.Unknown
			}
		}

		// Log the stream
		logEvent := i.logger.Info()

		if code != codes.OK {
			logEvent = i.logger.Warn()
		}

		if userID != "" {
			logEvent = logEvent.Str("user_id", userID)
		}

		logEvent.
			Str("method", info.FullMethod).
			Str("grpc_code", code.String()).
			Dur("duration", duration).
			Bool("is_server_stream", info.IsServerStream).
			Bool("is_client_stream", info.IsClientStream).
			Msg("gRPC stream")

		if err != nil {
			i.logger.Error().
				Err(err).
				Str("method", info.FullMethod).
				Str("grpc_code", code.String()).
				Msg("gRPC stream failed")
		}

		return err
	}
}
