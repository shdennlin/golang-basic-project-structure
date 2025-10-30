package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/shdennlin/golang-basic-project-structure/internal/application/service"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
	"github.com/rs/zerolog"
)

// UserHandler handles user-related requests
type UserHandler struct {
	userService *service.UserService
	logger      *zerolog.Logger
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService *service.UserService, logger *zerolog.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

// UpdateUserRequest represents the user update request payload
type UpdateUserRequest struct {
	Name *string `json:"name,omitempty"`
}

// UserListResponse represents the user list response
type UserListResponse struct {
	Users []UserDTO `json:"users"`
	Total int64     `json:"total"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
}

// GetUser retrieves a user by ID
// GET /api/v1/users/:id
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := chi.URLParam(r, "id")

	id, err := uuid.Parse(userID)
	if err != nil {
		h.logger.Error().Err(err).Str("user_id", userID).Msg("Invalid user ID format")
		h.writeError(w, errors.NewValidationError("invalid user ID format"))
		return
	}

	user, err := h.userService.GetByID(ctx, id)
	if err != nil {
		h.logger.Error().Err(err).Str("user_id", userID).Msg("Failed to find user")
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, h.userToDTO(user))
}

// ListUsers retrieves all users with pagination
// GET /api/v1/users?page=1&limit=10
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse pagination parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	users, total, err := h.userService.List(ctx, offset, limit)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to list users")
		h.writeError(w, err)
		return
	}

	userDTOs := make([]UserDTO, len(users))
	for i, user := range users {
		userDTOs[i] = h.userToDTO(user)
	}

	h.writeJSON(w, http.StatusOK, UserListResponse{
		Users: userDTOs,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

// UpdateUser updates a user's information
// PATCH /api/v1/users/:id
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := chi.URLParam(r, "id")

	id, err := uuid.Parse(userID)
	if err != nil {
		h.logger.Error().Err(err).Str("user_id", userID).Msg("Invalid user ID format")
		h.writeError(w, errors.NewValidationError("invalid user ID format"))
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error().Err(err).Msg("Failed to decode update request")
		h.writeError(w, errors.NewValidationError("invalid request payload"))
		return
	}

	// Update user using service
	user, err := h.userService.Update(ctx, id, req.Name, nil)
	if err != nil {
		h.logger.Error().
			Err(err).
			Str("user_id", userID).
			Msg("Failed to update user")
		h.writeError(w, err)
		return
	}

	h.logger.Info().
		Str("user_id", userID).
		Msg("User updated successfully")

	h.writeJSON(w, http.StatusOK, h.userToDTO(user))
}

// DeleteUser deletes a user (soft delete)
// DELETE /api/v1/users/:id
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := chi.URLParam(r, "id")

	id, err := uuid.Parse(userID)
	if err != nil {
		h.logger.Error().Err(err).Str("user_id", userID).Msg("Invalid user ID format")
		h.writeError(w, errors.NewValidationError("invalid user ID format"))
		return
	}

	if err := h.userService.Delete(ctx, id); err != nil {
		h.logger.Error().Err(err).Str("user_id", userID).Msg("Failed to delete user")
		h.writeError(w, err)
		return
	}

	h.logger.Info().
		Str("user_id", userID).
		Msg("User deleted successfully")

	w.WriteHeader(http.StatusNoContent)
}

// userToDTO converts a User model to UserDTO
func (h *UserHandler) userToDTO(user *model.User) UserDTO {
	return UserDTO{
		ID:        user.ID.String(),
		Email:     user.Email.String(),
		Name:      user.Name,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
	}
}

// writeJSON writes a JSON response
func (h *UserHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes an error response
func (h *UserHandler) writeError(w http.ResponseWriter, err error) {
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
