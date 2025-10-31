package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
	"github.com/shdennlin/golang-basic-project-structure/pkg/logger"
	"github.com/shdennlin/golang-basic-project-structure/pkg/middleware"
)

// UserService provides business logic for user operations
type UserService struct {
	userRepo repository.UserRepository
	logger   *logger.Logger
	metrics  *middleware.MetricsCollector
	tracer   *middleware.TracingHelper
}

// NewUserService creates a new UserService instance
func NewUserService(
	userRepo repository.UserRepository,
	log *logger.Logger,
	metrics *middleware.MetricsCollector,
	tracer *middleware.TracingHelper,
) *UserService {
	return &UserService{
		userRepo: userRepo,
		logger:   log,
		metrics:  metrics,
		tracer:   tracer,
	}
}

// Register creates a new user account
func (s *UserService) Register(ctx context.Context, email, name, password string) (*model.User, error) {
	// Start tracing span for this operation
	ctx, span := s.tracer.StartOperation(ctx, "UserService.Register")
	defer span.End()

	// Log the operation start
	s.logger.InfoCtx(ctx, "starting user registration")

	// Check if email already exists
	var existing *model.User
	err := s.tracer.TraceRepositoryCall(ctx, "UserRepository", "FindByEmail", func(ctx context.Context) error {
		var e error
		existing, e = s.userRepo.FindByEmail(ctx, email)
		return e
	})

	if err == nil && existing != nil {
		s.logger.WarnCtx(ctx, "registration failed: email already exists")
		middleware.AddAttribute(ctx, "error.type", "duplicate_email")
		return nil, errors.ConflictError("email already registered")
	}
	if err != nil && err != model.ErrUserNotFound {
		s.logger.ErrorWithErrCtx(ctx, err, "failed to check email uniqueness")
		middleware.RecordError(ctx, err)
		return nil, errors.InternalError("failed to check email uniqueness", err)
	}

	// Create user entity (domain validation happens here)
	user, err := model.NewUser(email, name, password)
	if err != nil {
		s.logger.ErrorWithErrCtx(ctx, err, "user validation failed")
		middleware.AddAttribute(ctx, "error.type", "validation_error")
		return nil, errors.ValidationError(err.Error())
	}

	// Persist user
	err = s.tracer.TraceRepositoryCall(ctx, "UserRepository", "Create", func(ctx context.Context) error {
		return s.userRepo.Create(ctx, user)
	})

	if err != nil {
		if err == model.ErrDuplicateEmail {
			s.logger.WarnCtx(ctx, "registration failed: email already exists (race condition)")
			middleware.AddAttribute(ctx, "error.type", "duplicate_email_race")
			return nil, errors.ConflictError("email already registered")
		}
		s.logger.ErrorWithErrCtx(ctx, err, "failed to create user")
		middleware.RecordError(ctx, err)
		return nil, errors.InternalError("failed to create user", err)
	}

	// Record business metric
	s.metrics.IncrementUserRegistrations()

	// Log successful registration
	s.logger.FromContext(ctx).WithField("user_id", user.ID.String()).Info("user registered successfully")
	middleware.AddAttribute(ctx, "user.id", user.ID.String())
	middleware.AddAttribute(ctx, "user.email", email)

	return user, nil
}

// Authenticate verifies user credentials and returns user if valid
func (s *UserService) Authenticate(ctx context.Context, email, password string) (*model.User, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if err == model.ErrUserNotFound {
			return nil, errors.AuthError("invalid email or password")
		}
		return nil, errors.InternalError("failed to fetch user", err)
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.ForbiddenError("account is deactivated")
	}

	// Verify password
	if !user.VerifyPassword(password) {
		return nil, errors.AuthError("invalid email or password")
	}

	return user, nil
}

// GetByID retrieves a user by their unique identifier
func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if err == model.ErrUserNotFound {
			return nil, errors.NotFoundError("user")
		}
		return nil, errors.InternalError("failed to fetch user", err)
	}

	return user, nil
}

// GetByEmail retrieves a user by their email address
func (s *UserService) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if err == model.ErrUserNotFound {
			return nil, errors.NotFoundError("user")
		}
		return nil, errors.InternalError("failed to fetch user", err)
	}

	return user, nil
}

// Update updates user information (name and/or password)
func (s *UserService) Update(ctx context.Context, id uuid.UUID, name *string, password *string) (*model.User, error) {
	// Fetch existing user
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if err == model.ErrUserNotFound {
			return nil, errors.NotFoundError("user")
		}
		return nil, errors.InternalError("failed to fetch user", err)
	}

	// Update name if provided
	if name != nil {
		if err := user.UpdateName(*name); err != nil {
			return nil, errors.ValidationError(err.Error())
		}
	}

	// Update password if provided
	if password != nil {
		if err := user.UpdatePassword(*password); err != nil {
			return nil, errors.ValidationError(err.Error())
		}
	}

	// Persist changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		if err == model.ErrUserNotFound {
			return nil, errors.NotFoundError("user")
		}
		if err == model.ErrDuplicateEmail {
			return nil, errors.ConflictError("email already in use")
		}
		return nil, errors.InternalError("failed to update user", err)
	}

	return user, nil
}

// ChangePassword changes a user's password after verifying the current password
func (s *UserService) ChangePassword(ctx context.Context, id uuid.UUID, currentPassword, newPassword string) error {
	// Fetch user
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to fetch user", err)
	}

	// Verify current password
	if !user.VerifyPassword(currentPassword) {
		return errors.AuthError("current password is incorrect")
	}

	// Update to new password
	if err := user.UpdatePassword(newPassword); err != nil {
		return errors.ValidationError(err.Error())
	}

	// Persist changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to update password", err)
	}

	return nil
}

// RecordLogin updates the last login timestamp for a user
func (s *UserService) RecordLogin(ctx context.Context, id uuid.UUID) error {
	// Fetch user
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to fetch user", err)
	}

	// Record login
	user.RecordLogin()

	// Persist changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		// Non-critical error, log but don't fail the login
		return fmt.Errorf("failed to record login time: %w", err)
	}

	return nil
}

// Delete performs a soft delete on a user account
func (s *UserService) Delete(ctx context.Context, id uuid.UUID) error {
	// Verify user exists
	_, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to fetch user", err)
	}

	// Soft delete
	if err := s.userRepo.Delete(ctx, id); err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to delete user", err)
	}

	return nil
}

// List retrieves a paginated list of users
func (s *UserService) List(ctx context.Context, offset, limit int) ([]*model.User, int64, error) {
	// Validate pagination parameters
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	users, total, err := s.userRepo.List(ctx, offset, limit)
	if err != nil {
		return nil, 0, errors.InternalError("failed to fetch users", err)
	}

	return users, total, nil
}

// Deactivate marks a user account as inactive
func (s *UserService) Deactivate(ctx context.Context, id uuid.UUID) error {
	// Fetch user
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to fetch user", err)
	}

	// Deactivate
	user.Deactivate()

	// Persist changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to deactivate user", err)
	}

	return nil
}

// Activate marks a user account as active
func (s *UserService) Activate(ctx context.Context, id uuid.UUID) error {
	// Fetch user
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to fetch user", err)
	}

	// Activate
	user.Activate()

	// Persist changes
	if err := s.userRepo.Update(ctx, user); err != nil {
		if err == model.ErrUserNotFound {
			return errors.NotFoundError("user")
		}
		return errors.InternalError("failed to activate user", err)
	}

	return nil
}
