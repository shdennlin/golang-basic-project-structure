package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
)

// PostgresUserRepository implements repository.UserRepository using PostgreSQL with GORM
type PostgresUserRepository struct {
	db *gorm.DB
}

// NewPostgresUserRepository creates a new PostgreSQL user repository
func NewPostgresUserRepository(db *gorm.DB) repository.UserRepository {
	return &PostgresUserRepository{db: db}
}

// Create creates a new user in the database
func (r *PostgresUserRepository) Create(ctx context.Context, user *model.User) error {
	userModel, err := ToUserModel(user)
	if err != nil {
		return fmt.Errorf("failed to convert user to model: %w", err)
	}

	if err := r.db.WithContext(ctx).Create(userModel).Error; err != nil {
		return mapUserError(err)
	}

	return nil
}

// FindByID retrieves a user by their unique identifier
func (r *PostgresUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var userModel UserModel

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&userModel).Error

	if err != nil {
		return nil, mapUserError(err)
	}

	return ToUserDomain(&userModel)
}

// FindByEmail retrieves a user by their email address (case-insensitive)
func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var userModel UserModel

	// Use LOWER() for case-insensitive comparison
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?)", email).
		First(&userModel).Error

	if err != nil {
		return nil, mapUserError(err)
	}

	return ToUserDomain(&userModel)
}

// Update updates an existing user's information
func (r *PostgresUserRepository) Update(ctx context.Context, user *model.User) error {
	userModel, err := ToUserModel(user)
	if err != nil {
		return fmt.Errorf("failed to convert user to model: %w", err)
	}

	// Update only specific fields (exclude ID and CreatedAt)
	result := r.db.WithContext(ctx).
		Model(&UserModel{}).
		Where("id = ?", user.ID).
		Updates(map[string]interface{}{
			"email":         userModel.Email,
			"name":          userModel.Name,
			"password_hash": userModel.PasswordHash,
			"is_active":     userModel.IsActive,
			"updated_at":    userModel.UpdatedAt,
			"last_login_at": userModel.LastLoginAt,
		})

	if result.Error != nil {
		return mapUserError(result.Error)
	}

	if result.RowsAffected == 0 {
		return model.ErrUserNotFound
	}

	return nil
}

// Delete performs a soft delete by setting IsActive to false
func (r *PostgresUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&UserModel{}).
		Where("id = ?", id).
		Update("is_active", false)

	if result.Error != nil {
		return mapUserError(result.Error)
	}

	if result.RowsAffected == 0 {
		return model.ErrUserNotFound
	}

	return nil
}

// List retrieves a paginated list of users
func (r *PostgresUserRepository) List(ctx context.Context, offset, limit int) ([]*model.User, int64, error) {
	var userModels []UserModel
	var total int64

	// Count total users
	if err := r.db.WithContext(ctx).Model(&UserModel{}).Count(&total).Error; err != nil {
		return nil, 0, mapUserError(err)
	}

	// Get paginated results
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&userModels).Error

	if err != nil {
		return nil, 0, mapUserError(err)
	}

	// Convert to domain models
	users := make([]*model.User, 0, len(userModels))
	for _, userModel := range userModels {
		user, err := ToUserDomain(&userModel)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to convert user model: %w", err)
		}
		users = append(users, user)
	}

	return users, total, nil
}

// mapUserError maps GORM errors to domain errors
func mapUserError(err error) error {
	if err == nil {
		return nil
	}

	// Record not found
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrUserNotFound
	}

	// Duplicate key (unique constraint violation)
	if errors.Is(err, gorm.ErrDuplicatedKey) ||
	   strings.Contains(err.Error(), "duplicate key") ||
	   strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return model.ErrDuplicateEmail
	}

	// Foreign key violation
	if strings.Contains(err.Error(), "foreign key constraint") {
		return fmt.Errorf("foreign key constraint violation: %w", err)
	}

	// Generic database error
	return fmt.Errorf("database error: %w", err)
}
