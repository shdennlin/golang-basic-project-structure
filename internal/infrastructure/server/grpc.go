package server

import (
	"context"
	"fmt"
	"net"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"

	grpcapi "github.com/shdennlin/golang-basic-project-structure/internal/adapter/api/grpc"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/config"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/di"
)

// GRPCServer represents the gRPC API server
type GRPCServer struct {
	config    *config.Config
	container *di.Container
	logger    *zerolog.Logger
	server    *grpc.Server
	listener  net.Listener
}

// NewGRPCServer creates a new gRPC server instance
func NewGRPCServer(cfg *config.Config, container *di.Container, logger *zerolog.Logger) *GRPCServer {
	// Initialize gRPC server with all services and interceptors
	grpcServer := grpcapi.NewServer(container, logger)

	return &GRPCServer{
		config:    cfg,
		container: container,
		logger:    logger,
		server:    grpcServer,
	}
}

// Start starts the gRPC server
func (s *GRPCServer) Start(addr string) error {
	// Create TCP listener
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to create TCP listener: %w", err)
	}

	s.listener = listener

	s.logger.Info().
		Str("addr", addr).
		Msg("gRPC server listening")

	// Start serving (this blocks until shutdown)
	if err := s.server.Serve(listener); err != nil {
		return fmt.Errorf("failed to start gRPC server: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the gRPC server
func (s *GRPCServer) Shutdown(ctx context.Context) error {
	if s.server == nil {
		return nil
	}

	s.logger.Info().Msg("Shutting down gRPC server...")

	// Use a channel to signal completion
	done := make(chan struct{})

	go func() {
		// GracefulStop waits for all active RPCs to complete
		s.server.GracefulStop()
		close(done)
	}()

	// Wait for graceful shutdown or context timeout
	select {
	case <-done:
		s.logger.Info().Msg("gRPC server shutdown complete")
		return nil
	case <-ctx.Done():
		// Force stop if graceful shutdown takes too long
		s.logger.Warn().Msg("gRPC server shutdown timeout, forcing stop")
		s.server.Stop()
		return fmt.Errorf("gRPC server shutdown timeout")
	}
}

// GetAddr returns the server address
func (s *GRPCServer) GetAddr() string {
	if s.listener != nil {
		return s.listener.Addr().String()
	}
	return ""
}
