package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/rs/zerolog"
	"github.com/shdennlin/golang-basic-project-structure/pkg/jwt"
)

// AuthMiddleware provides JWT authentication middleware for Chi router
type AuthMiddleware struct {
	jwtSecret string
	logger    *zerolog.Logger
}

// NewAuthMiddleware creates a new AuthMiddleware
func NewAuthMiddleware(jwtSecret string, logger *zerolog.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret: jwtSecret,
		logger:    logger,
	}
}

// Handler returns the middleware handler function
func (m *AuthMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			m.writeUnauthorized(w, "missing authorization header")
			return
		}

		// Check Bearer scheme
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			m.writeUnauthorized(w, "invalid authorization header format")
			return
		}

		token := parts[1]

		// Validate JWT token
		claims, err := jwt.Validate(token, m.jwtSecret)
		if err != nil {
			m.logger.Warn().
				Err(err).
				Msg("Invalid JWT token")
			m.writeUnauthorized(w, "invalid or expired token")
			return
		}

		// Add user information to context
		ctx := r.Context()
		ctx = context.WithValue(ctx, "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "user_email", claims.Email)
		ctx = context.WithValue(ctx, "user_name", claims.Name)

		// Call next handler with enriched context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// writeUnauthorized writes an unauthorized response
func (m *AuthMiddleware) writeUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"error":"` + message + `"}`))
}
