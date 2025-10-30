package grpc

import (
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	taskv1 "github.com/shdennlin/golang-basic-project-structure/api/proto/task/v1"
	"github.com/shdennlin/golang-basic-project-structure/internal/adapter/api/grpc/interceptor"
	"github.com/shdennlin/golang-basic-project-structure/internal/adapter/api/grpc/server"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/di"
)

// NewServer creates and configures a gRPC server with all services and interceptors
func NewServer(container *di.Container, logger *zerolog.Logger) *grpc.Server {
	// ========================================
	// Create Interceptors
	// ========================================

	authInterceptor := interceptor.NewAuthInterceptor(
		container.GetConfig().JWT.Secret,
		logger,
	)

	loggingInterceptor := interceptor.NewLoggingInterceptor(logger)

	// ========================================
	// Configure gRPC Server Options
	// ========================================

	opts := []grpc.ServerOption{
		// Chain unary interceptors (executed in order)
		grpc.ChainUnaryInterceptor(
			loggingInterceptor.Unary(), // Logging first
			authInterceptor.Unary(),    // Then authentication
		),
		// Chain stream interceptors (executed in order)
		grpc.ChainStreamInterceptor(
			loggingInterceptor.Stream(), // Logging first
			authInterceptor.Stream(),    // Then authentication
		),
	}

	// Create gRPC server with options
	grpcServer := grpc.NewServer(opts...)

	// ========================================
	// Register Services
	// ========================================

	// Register TaskService
	taskServer := server.NewTaskServer(
		container.GetTaskService(),
		container.GetAttachmentService(),
		logger,
	)
	taskv1.RegisterTaskServiceServer(grpcServer, taskServer)

	// Register UserService
	userServer := server.NewUserServer(
		container.GetUserService(),
		container.GetConfig().JWT.Secret,
		logger,
	)
	taskv1.RegisterUserServiceServer(grpcServer, userServer)

	// Register HealthService
	healthServer := server.NewHealthServer(container, logger)
	taskv1.RegisterHealthServiceServer(grpcServer, healthServer)

	// ========================================
	// Enable gRPC Reflection (for development/debugging)
	// ========================================

	// Reflection allows tools like grpcurl to introspect the server
	reflection.Register(grpcServer)

	logger.Info().Msg("gRPC server configured with all services and interceptors")

	return grpcServer
}
