package interceptor

import (
	"context"
	"strings"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/shdennlin/golang-basic-project-structure/pkg/jwt"
)

// AuthInterceptor handles JWT authentication for gRPC requests
type AuthInterceptor struct {
	jwtSecret      string
	logger         *zerolog.Logger
	publicMethods  map[string]bool // Methods that don't require authentication
}

// NewAuthInterceptor creates a new AuthInterceptor
func NewAuthInterceptor(jwtSecret string, logger *zerolog.Logger) *AuthInterceptor {
	// Define public methods that don't require authentication
	publicMethods := map[string]bool{
		"/task.v1.UserService/Register":      true,
		"/task.v1.UserService/Login":         true,
		"/task.v1.HealthService/Check":       true,
		"/task.v1.HealthService/Ready":       true,
	}

	return &AuthInterceptor{
		jwtSecret:     jwtSecret,
		logger:        logger,
		publicMethods: publicMethods,
	}
}

// Unary returns a unary server interceptor for authentication
func (i *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Check if method requires authentication
		if i.publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		// Extract metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			i.logger.Warn().
				Str("method", info.FullMethod).
				Msg("Missing metadata in gRPC request")
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Get authorization header
		values := md.Get("authorization")
		if len(values) == 0 {
			i.logger.Warn().
				Str("method", info.FullMethod).
				Msg("Missing authorization header")
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		// Parse Bearer token
		authHeader := values[0]
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			i.logger.Warn().
				Str("method", info.FullMethod).
				Msg("Invalid authorization header format")
			return nil, status.Error(codes.Unauthenticated, "invalid authorization header format")
		}

		token := parts[1]

		// Validate JWT token
		claims, err := jwt.Validate(token, i.jwtSecret)
		if err != nil {
			i.logger.Warn().
				Err(err).
				Str("method", info.FullMethod).
				Msg("Invalid JWT token")
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		// Add user information to context
		ctx = context.WithValue(ctx, "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "user_email", claims.Email)
		ctx = context.WithValue(ctx, "user_name", claims.Name)

		i.logger.Debug().
			Str("method", info.FullMethod).
			Str("user_id", claims.UserID).
			Msg("Authenticated gRPC request")

		// Continue with the request
		return handler(ctx, req)
	}
}

// Stream returns a stream server interceptor for authentication
func (i *AuthInterceptor) Stream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		// Check if method requires authentication
		if i.publicMethods[info.FullMethod] {
			return handler(srv, ss)
		}

		// Extract metadata from context
		ctx := ss.Context()
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			i.logger.Warn().
				Str("method", info.FullMethod).
				Msg("Missing metadata in gRPC stream")
			return status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Get authorization header
		values := md.Get("authorization")
		if len(values) == 0 {
			i.logger.Warn().
				Str("method", info.FullMethod).
				Msg("Missing authorization header in stream")
			return status.Error(codes.Unauthenticated, "missing authorization header")
		}

		// Parse Bearer token
		authHeader := values[0]
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			i.logger.Warn().
				Str("method", info.FullMethod).
				Msg("Invalid authorization header format in stream")
			return status.Error(codes.Unauthenticated, "invalid authorization header format")
		}

		token := parts[1]

		// Validate JWT token
		claims, err := jwt.Validate(token, i.jwtSecret)
		if err != nil {
			i.logger.Warn().
				Err(err).
				Str("method", info.FullMethod).
				Msg("Invalid JWT token in stream")
			return status.Error(codes.Unauthenticated, "invalid token")
		}

		// Add user information to context
		ctx = context.WithValue(ctx, "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "user_email", claims.Email)
		ctx = context.WithValue(ctx, "user_name", claims.Name)

		// Wrap the stream with new context
		wrappedStream := &wrappedServerStream{
			ServerStream: ss,
			ctx:          ctx,
		}

		i.logger.Debug().
			Str("method", info.FullMethod).
			Str("user_id", claims.UserID).
			Msg("Authenticated gRPC stream")

		// Continue with the stream
		return handler(srv, wrappedStream)
	}
}

// wrappedServerStream wraps grpc.ServerStream with a custom context
type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context returns the wrapper's context
func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}
