package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/shdennlin/golang-basic-project-structure/internal/application/service"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
	"github.com/shdennlin/golang-basic-project-structure/pkg/jwt"
	"github.com/rs/zerolog"
)

// AuthHandler handles authentication-related requests
type AuthHandler struct {
	userService *service.UserService
	jwtSecret   string
	logger      *zerolog.Logger
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(userService *service.UserService, jwtSecret string, logger *zerolog.Logger) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		jwtSecret:   jwtSecret,
		logger:      logger,
	}
}

// RegisterRequest represents the registration request payload
type RegisterRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse represents the authentication response
type AuthResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      UserDTO   `json:"user"`
}

// UserDTO represents user data in responses
type UserDTO struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// Register handles user registration
// POST /api/v1/auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error().Err(err).Msg("Failed to decode registration request")
		h.writeError(w, errors.NewValidationError("invalid request payload"))
		return
	}

	// Validate request
	if req.Email == "" || req.Name == "" || req.Password == "" {
		h.writeError(w, errors.NewValidationError("email, name, and password are required"))
		return
	}

	// Create user
	user, err := h.userService.Register(ctx, req.Email, req.Name, req.Password)
	if err != nil {
		h.logger.Error().
			Err(err).
			Str("email", req.Email).
			Msg("Failed to create user")
		h.writeError(w, err)
		return
	}

	// Generate JWT token
	token, expiresAt, err := h.generateToken(user)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate token")
		h.writeError(w, errors.NewInternalError("authentication failed"))
		return
	}

	h.logger.Info().
		Str("user_id", user.ID.String()).
		Str("email", user.Email.String()).
		Msg("User registered successfully")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      h.userToDTO(user),
	})
}

// Login handles user login
// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error().Err(err).Msg("Failed to decode login request")
		h.writeError(w, errors.NewValidationError("invalid request payload"))
		return
	}

	// Validate request
	if req.Email == "" || req.Password == "" {
		h.writeError(w, errors.NewValidationError("email and password are required"))
		return
	}

	// Authenticate user
	user, err := h.userService.Authenticate(ctx, req.Email, req.Password)
	if err != nil {
		h.logger.Warn().
			Err(err).
			Str("email", req.Email).
			Msg("Authentication failed")
		h.writeError(w, errors.NewAuthError("invalid credentials"))
		return
	}

	// Generate JWT token
	token, expiresAt, err := h.generateToken(user)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate token")
		h.writeError(w, errors.NewInternalError("authentication failed"))
		return
	}

	// Update last login timestamp
	if err := h.userService.RecordLogin(ctx, user.ID); err != nil {
		h.logger.Warn().
			Err(err).
			Str("user_id", user.ID.String()).
			Msg("Failed to update last login timestamp")
		// Non-critical error, continue with login
	}

	h.logger.Info().
		Str("user_id", user.ID.String()).
		Str("email", user.Email.String()).
		Msg("User logged in successfully")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(AuthResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      h.userToDTO(user),
	})
}

// generateToken creates a JWT token for the user
func (h *AuthHandler) generateToken(user *model.User) (string, time.Time, error) {
	expiresAt := time.Now().Add(24 * time.Hour) // 24 hour expiry

	claims := jwt.Claims{
		UserID: user.ID.String(),
		Email:  user.Email.String(),
		Name:   user.Name,
	}

	token, err := jwt.Generate(claims, h.jwtSecret, expiresAt)
	if err != nil {
		return "", time.Time{}, err
	}

	return token, expiresAt, nil
}

// userToDTO converts a User model to UserDTO
func (h *AuthHandler) userToDTO(user *model.User) UserDTO {
	return UserDTO{
		ID:        user.ID.String(),
		Email:     user.Email.String(),
		Name:      user.Name,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
	}
}

// writeError writes an error response
func (h *AuthHandler) writeError(w http.ResponseWriter, err error) {
	var statusCode int
	var message string

	// Use the error helpers from pkg/errors
	if errors.IsValidation(err) {
		statusCode = http.StatusBadRequest
		message = err.Error()
	} else if errors.IsAuth(err) {
		statusCode = http.StatusUnauthorized
		message = err.Error()
	} else if errors.IsNotFound(err) {
		statusCode = http.StatusNotFound
		message = err.Error()
	} else if errors.IsInternal(err) {
		statusCode = http.StatusInternalServerError
		message = "internal server error"
	} else {
		statusCode = http.StatusInternalServerError
		message = "internal server error"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
