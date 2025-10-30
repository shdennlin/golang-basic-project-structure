package server

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	taskv1 "github.com/shdennlin/golang-basic-project-structure/api/proto/task/v1"
	"github.com/shdennlin/golang-basic-project-structure/internal/application/service"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
	"github.com/shdennlin/golang-basic-project-structure/pkg/jwt"
)

// UserServer implements the gRPC UserService
type UserServer struct {
	taskv1.UnimplementedUserServiceServer
	userService *service.UserService
	jwtSecret   string
	logger      *zerolog.Logger
}

// NewUserServer creates a new UserServer
func NewUserServer(userService *service.UserService, jwtSecret string, logger *zerolog.Logger) *UserServer {
	return &UserServer{
		userService: userService,
		jwtSecret:   jwtSecret,
		logger:      logger,
	}
}

// Register handles user registration
func (s *UserServer) Register(ctx context.Context, req *taskv1.RegisterRequest) (*taskv1.AuthResponse, error) {
	// Validate request
	if req.Email == "" || req.Name == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email, name, and password are required")
	}

	// Create user
	user, err := s.userService.Register(ctx, req.Email, req.Name, req.Password)
	if err != nil {
		s.logger.Error().Err(err).Str("email", req.Email).Msg("Failed to register user")
		return nil, s.handleServiceError(err)
	}

	// Generate JWT token
	token, expiresAt, err := s.generateToken(user)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to generate token")
		return nil, status.Error(codes.Internal, "authentication failed")
	}

	s.logger.Info().
		Str("user_id", user.ID.String()).
		Str("email", user.Email.String()).
		Msg("User registered via gRPC")

	return &taskv1.AuthResponse{
		User:      s.modelToProtoUser(user),
		Token:     token,
		ExpiresAt: timestamppb.New(expiresAt),
	}, nil
}

// Login handles user login
func (s *UserServer) Login(ctx context.Context, req *taskv1.LoginRequest) (*taskv1.AuthResponse, error) {
	// Validate request
	if req.Email == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password are required")
	}

	// Authenticate user
	user, err := s.userService.Authenticate(ctx, req.Email, req.Password)
	if err != nil {
		s.logger.Warn().Err(err).Str("email", req.Email).Msg("Authentication failed")
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	// Generate JWT token
	token, expiresAt, err := s.generateToken(user)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to generate token")
		return nil, status.Error(codes.Internal, "authentication failed")
	}

	// Update last login timestamp
	if err := s.userService.RecordLogin(ctx, user.ID); err != nil {
		s.logger.Warn().
			Err(err).
			Str("user_id", user.ID.String()).
			Msg("Failed to update last login timestamp")
		// Non-critical error, continue with login
	}

	s.logger.Info().
		Str("user_id", user.ID.String()).
		Str("email", user.Email.String()).
		Msg("User logged in via gRPC")

	return &taskv1.AuthResponse{
		User:      s.modelToProtoUser(user),
		Token:     token,
		ExpiresAt: timestamppb.New(expiresAt),
	}, nil
}

// GetMe retrieves the current user's profile
func (s *UserServer) GetMe(ctx context.Context, _ *emptypb.Empty) (*taskv1.UserResponse, error) {
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	user, err := s.userService.GetByID(ctx, userID)
	if err != nil {
		s.logger.Error().Err(err).Str("user_id", userID.String()).Msg("Failed to get user")
		return nil, s.handleServiceError(err)
	}

	return &taskv1.UserResponse{
		User: s.modelToProtoUser(user),
	}, nil
}

// UpdateMe updates the current user's profile
func (s *UserServer) UpdateMe(ctx context.Context, req *taskv1.UpdateUserRequest) (*taskv1.UserResponse, error) {
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	// Prepare optional fields
	var name *string
	if req.Name != "" {
		name = &req.Name
	}

	var email *string
	if req.Email != "" {
		email = &req.Email
	}

	// Update user
	user, err := s.userService.Update(ctx, userID, name, email)
	if err != nil {
		s.logger.Error().Err(err).Str("user_id", userID.String()).Msg("Failed to update user")
		return nil, s.handleServiceError(err)
	}

	s.logger.Info().Str("user_id", userID.String()).Msg("User updated via gRPC")

	return &taskv1.UserResponse{
		User: s.modelToProtoUser(user),
	}, nil
}

// generateToken creates a JWT token for the user
func (s *UserServer) generateToken(user *model.User) (string, time.Time, error) {
	expiresAt := time.Now().Add(24 * time.Hour)

	claims := jwt.Claims{
		UserID: user.ID.String(),
		Email:  user.Email.String(),
		Name:   user.Name,
	}

	token, err := jwt.Generate(claims, s.jwtSecret, expiresAt)
	if err != nil {
		return "", time.Time{}, err
	}

	return token, expiresAt, nil
}

// Helper: getUserIDFromContext extracts user ID from gRPC context
func (s *UserServer) getUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	userIDStr, ok := ctx.Value("user_id").(string)
	if !ok || userIDStr == "" {
		return uuid.Nil, errors.NewAuthError("user ID not found in context")
	}
	return uuid.Parse(userIDStr)
}

// Helper: handleServiceError converts service errors to gRPC status codes
func (s *UserServer) handleServiceError(err error) error {
	if errors.IsValidation(err) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	if errors.IsAuth(err) {
		return status.Error(codes.Unauthenticated, err.Error())
	}
	if errors.IsNotFound(err) {
		return status.Error(codes.NotFound, err.Error())
	}
	if errors.IsInternal(err) {
		return status.Error(codes.Internal, "internal server error")
	}
	return status.Error(codes.Unknown, "unknown error")
}

// Helper: modelToProtoUser converts domain model User to proto User
func (s *UserServer) modelToProtoUser(user *model.User) *taskv1.User {
	return &taskv1.User{
		Id:        user.ID.String(),
		Email:     user.Email.String(),
		Name:      user.Name,
		IsActive:  user.IsActive,
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
	}
}
