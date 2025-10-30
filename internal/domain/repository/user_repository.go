package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
)

// UserRepository defines the interface for user data access operations.
// Implementations can use PostgreSQL, MongoDB, or other storage backends.
type UserRepository interface {
	// Create creates a new user in the repository.
	// Returns error if email already exists or validation fails.
	Create(ctx context.Context, user *model.User) error

	// FindByID retrieves a user by their unique identifier.
	// Returns ErrUserNotFound if user doesn't exist.
	FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)

	// FindByEmail retrieves a user by their email address.
	// Email comparison is case-insensitive.
	// Returns ErrUserNotFound if user doesn't exist.
	FindByEmail(ctx context.Context, email string) (*model.User, error)

	// Update updates an existing user's information.
	// Only modifiable fields are updated (email, name, password, IsActive).
	// Returns ErrUserNotFound if user doesn't exist.
	Update(ctx context.Context, user *model.User) error

	// Delete performs a soft delete by setting IsActive to false.
	// User data is retained for audit purposes.
	// Returns ErrUserNotFound if user doesn't exist.
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves a paginated list of users.
	// Returns slice of users, total count, and error.
	// offset: number of records to skip
	// limit: maximum number of records to return
	List(ctx context.Context, offset, limit int) ([]*model.User, int64, error)
}
