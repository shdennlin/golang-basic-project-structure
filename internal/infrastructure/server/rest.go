package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"github.com/shdennlin/golang-basic-project-structure/internal/adapter/api/rest"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/config"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/di"
)

// RESTServer represents the REST API server
type RESTServer struct {
	config    *config.Config
	container *di.Container
	logger    *zerolog.Logger
	server    *http.Server
	router    http.Handler
}

// NewRESTServer creates a new REST server instance
func NewRESTServer(cfg *config.Config, container *di.Container, logger *zerolog.Logger) *RESTServer {
	// Initialize Chi router with all handlers and middleware
	router := rest.NewRouter(container, logger)

	return &RESTServer{
		config:    cfg,
		container: container,
		logger:    logger,
		router:    router,
	}
}

// Start starts the REST server
func (s *RESTServer) Start(addr string) error {
	// Create HTTP server
	s.server = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	s.logger.Info().
		Str("addr", addr).
		Msg("REST server listening")

	// Start server (this blocks until shutdown)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start REST server: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the REST server
func (s *RESTServer) Shutdown(ctx context.Context) error {
	if s.server == nil {
		return nil
	}

	s.logger.Info().Msg("Shutting down REST server...")

	if err := s.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown REST server: %w", err)
	}

	s.logger.Info().Msg("REST server shutdown complete")
	return nil
}

// GetAddr returns the server address
func (s *RESTServer) GetAddr() string {
	if s.server != nil {
		return s.server.Addr
	}
	return ""
}
