package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/shdennlin/golang-basic-project-structure/pkg/jwt"
)

// ContextKey type for context keys
type ContextKey string

const (
	// UserIDKey is the context key for user ID
	UserIDKey ContextKey = "user_id"
	// EmailKey is the context key for user email
	EmailKey ContextKey = "user_email"
	// ClaimsKey is the context key for JWT claims
	ClaimsKey ContextKey = "jwt_claims"
)

// AuthMiddleware handles JWT authentication
type AuthMiddleware struct {
	jwtManager *jwt.Manager
}

// NewAuthMiddleware creates a new AuthMiddleware
func NewAuthMiddleware(jwtManager *jwt.Manager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

// HTTP returns an HTTP middleware handler
func (m *AuthMiddleware) HTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		// Extract token from Bearer scheme
		token, err := jwt.ExtractTokenFromBearer(authHeader)
		if err != nil {
			http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
			return
		}

		// Validate token
		claims, err := m.jwtManager.Validate(token)
		if err != nil {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Parse user ID from claims
		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			http.Error(w, "invalid user ID in token", http.StatusUnauthorized)
			return
		}

		// Add claims to context
		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)
		ctx = context.WithValue(ctx, ClaimsKey, claims)

		// Continue with the authenticated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// HTTPFunc returns an HTTP middleware function
func (m *AuthMiddleware) HTTPFunc(next http.HandlerFunc) http.HandlerFunc {
	return m.HTTP(next).ServeHTTP
}

// GRPCUnary returns a gRPC unary server interceptor
func (m *AuthMiddleware) GRPCUnary() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// Extract metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Extract authorization header
		authHeaders := md.Get("authorization")
		if len(authHeaders) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}

		authHeader := authHeaders[0]

		// Extract token from Bearer scheme
		token, err := jwt.ExtractTokenFromBearer(authHeader)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization header format")
		}

		// Validate token
		claims, err := m.jwtManager.Validate(token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
		}

		// Parse user ID from claims
		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid user ID in token")
		}

		// Add claims to context
		ctx = context.WithValue(ctx, UserIDKey, userID)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)
		ctx = context.WithValue(ctx, ClaimsKey, claims)

		// Continue with the authenticated context
		return handler(ctx, req)
	}
}

// GRPCStream returns a gRPC stream server interceptor
func (m *AuthMiddleware) GRPCStream() grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		// Extract metadata from context
		ctx := ss.Context()
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return status.Error(codes.Unauthenticated, "missing metadata")
		}

		// Extract authorization header
		authHeaders := md.Get("authorization")
		if len(authHeaders) == 0 {
			return status.Error(codes.Unauthenticated, "missing authorization header")
		}

		authHeader := authHeaders[0]

		// Extract token from Bearer scheme
		token, err := jwt.ExtractTokenFromBearer(authHeader)
		if err != nil {
			return status.Error(codes.Unauthenticated, "invalid authorization header format")
		}

		// Validate token
		claims, err := m.jwtManager.Validate(token)
		if err != nil {
			return status.Error(codes.Unauthenticated, "invalid or expired token")
		}

		// Parse user ID from claims
		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			return status.Error(codes.Unauthenticated, "invalid user ID in token")
		}

		// Add claims to context
		ctx = context.WithValue(ctx, UserIDKey, userID)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)
		ctx = context.WithValue(ctx, ClaimsKey, claims)

		// Create wrapped stream with authenticated context
		wrappedStream := &authenticatedStream{
			ServerStream: ss,
			ctx:          ctx,
		}

		// Continue with the authenticated context
		return handler(srv, wrappedStream)
	}
}

// authenticatedStream wraps grpc.ServerStream with authenticated context
type authenticatedStream struct {
	grpc.ServerStream
	ctx context.Context
}

// Context returns the authenticated context
func (s *authenticatedStream) Context() context.Context {
	return s.ctx
}

// GraphQL returns a middleware function for GraphQL resolvers
// This can be used with gqlgen's directive or as a middleware
func (m *AuthMiddleware) GraphQL(ctx context.Context, obj interface{}, next func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	// Try to extract token from HTTP request (if available)
	if token := extractTokenFromGraphQLContext(ctx); token != "" {
		// Validate token
		claims, err := m.jwtManager.Validate(token)
		if err != nil {
			return nil, fmt.Errorf("authentication failed: %w", err)
		}

		// Parse user ID from claims
		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			return nil, fmt.Errorf("invalid user ID in token: %w", err)
		}

		// Add claims to context
		ctx = context.WithValue(ctx, UserIDKey, userID)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)
		ctx = context.WithValue(ctx, ClaimsKey, claims)
	} else {
		return nil, fmt.Errorf("missing authentication token")
	}

	// Continue with the authenticated context
	return next(ctx)
}

// extractTokenFromGraphQLContext extracts token from GraphQL context
// This works with standard HTTP-based GraphQL servers
func extractTokenFromGraphQLContext(ctx context.Context) string {
	// Try to extract from HTTP request (common in GraphQL servers)
	if req, ok := ctx.Value("http.request").(*http.Request); ok {
		authHeader := req.Header.Get("Authorization")
		if token, err := jwt.ExtractTokenFromBearer(authHeader); err == nil {
			return token
		}
	}

	// Try to extract from gRPC metadata
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if authHeaders := md.Get("authorization"); len(authHeaders) > 0 {
			if token, err := jwt.ExtractTokenFromBearer(authHeaders[0]); err == nil {
				return token
			}
		}
	}

	return ""
}

// GetUserID extracts user ID from context
func GetUserID(ctx context.Context) (uuid.UUID, error) {
	userID, ok := ctx.Value(UserIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, fmt.Errorf("user ID not found in context")
	}
	return userID, nil
}

// MustGetUserID extracts user ID from context, panics if not found
func MustGetUserID(ctx context.Context) uuid.UUID {
	userID, err := GetUserID(ctx)
	if err != nil {
		panic(err)
	}
	return userID
}

// GetEmail extracts email from context
func GetEmail(ctx context.Context) (string, error) {
	email, ok := ctx.Value(EmailKey).(string)
	if !ok {
		return "", fmt.Errorf("email not found in context")
	}
	return email, nil
}

// GetClaims extracts JWT claims from context
func GetClaims(ctx context.Context) (*jwt.Claims, error) {
	claims, ok := ctx.Value(ClaimsKey).(*jwt.Claims)
	if !ok {
		return nil, fmt.Errorf("claims not found in context")
	}
	return claims, nil
}

// OptionalAuth creates an optional authentication middleware
// If token is present, it validates and adds to context
// If token is missing, it continues without authentication
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			// Try to extract and validate token
			if token, err := jwt.ExtractTokenFromBearer(authHeader); err == nil {
				if claims, err := m.jwtManager.Validate(token); err == nil {
					if userID, err := uuid.Parse(claims.UserID); err == nil {
						// Add claims to context
						ctx := context.WithValue(r.Context(), UserIDKey, userID)
						ctx = context.WithValue(ctx, EmailKey, claims.Email)
						ctx = context.WithValue(ctx, ClaimsKey, claims)
						r = r.WithContext(ctx)
					}
				}
			}
		}

		// Continue regardless of authentication status
		next.ServeHTTP(w, r)
	})
}

// RequireRole creates a role-based authorization middleware
// Note: This requires custom claims with role information
func (m *AuthMiddleware) RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get claims from context (assumes auth middleware was already applied)
			claims, err := GetClaims(r.Context())
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			// Check if user has required role
			// Note: This is a placeholder - actual implementation depends on your Claims structure
			// You may need to extend jwt.Claims to include roles
			_ = claims
			hasRole := false
			for _, role := range roles {
				// TODO: Implement role checking logic based on your Claims structure
				_ = role
				// if claims.HasRole(role) {
				//     hasRole = true
				//     break
				// }
			}

			if !hasRole && len(roles) > 0 {
				http.Error(w, "forbidden: insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// IsAuthenticated checks if the context contains authentication information
func IsAuthenticated(ctx context.Context) bool {
	_, err := GetUserID(ctx)
	return err == nil
}

// TokenValidator provides a way to validate tokens without middleware
type TokenValidator struct {
	jwtManager *jwt.Manager
}

// NewTokenValidator creates a new TokenValidator
func NewTokenValidator(jwtManager *jwt.Manager) *TokenValidator {
	return &TokenValidator{
		jwtManager: jwtManager,
	}
}

// ValidateToken validates a token string and returns user ID and email
func (v *TokenValidator) ValidateToken(tokenString string) (uuid.UUID, string, error) {
	// Remove Bearer prefix if present
	token := strings.TrimPrefix(tokenString, "Bearer ")

	// Validate token
	claims, err := v.jwtManager.Validate(token)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("invalid token: %w", err)
	}

	// Parse user ID
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("invalid user ID in token: %w", err)
	}

	return userID, claims.Email, nil
}
