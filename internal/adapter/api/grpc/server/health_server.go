package server

import (
	"context"

	"github.com/rs/zerolog"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	taskv1 "github.com/shdennlin/golang-basic-project-structure/api/proto/task/v1"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/di"
)

// HealthServer implements the gRPC HealthService
type HealthServer struct {
	taskv1.UnimplementedHealthServiceServer
	container *di.Container
	logger    *zerolog.Logger
}

// NewHealthServer creates a new HealthServer
func NewHealthServer(container *di.Container, logger *zerolog.Logger) *HealthServer {
	return &HealthServer{
		container: container,
		logger:    logger,
	}
}

// Check performs a basic health check
func (s *HealthServer) Check(ctx context.Context, _ *emptypb.Empty) (*taskv1.HealthResponse, error) {
	s.logger.Debug().Msg("Health check via gRPC")

	return &taskv1.HealthResponse{
		Status:    "healthy",
		Timestamp: timestamppb.Now(),
	}, nil
}

// Ready performs a readiness check including dependencies
func (s *HealthServer) Ready(ctx context.Context, _ *emptypb.Empty) (*taskv1.ReadyResponse, error) {
	// Perform dependency health checks using container's Health method
	checks := s.container.Health(ctx)

	// Determine overall status
	overallStatus := "ready"
	for service, health := range checks {
		if health != "healthy" {
			overallStatus = "not_ready"
			s.logger.Warn().
				Str("service", service).
				Str("status", health).
				Msg("Service not ready")
		}
	}

	s.logger.Debug().
		Str("status", overallStatus).
		Interface("checks", checks).
		Msg("Readiness check via gRPC")

	return &taskv1.ReadyResponse{
		Status: overallStatus,
		Checks: checks,
	}, nil
}
