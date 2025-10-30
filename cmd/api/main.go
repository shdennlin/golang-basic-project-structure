package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/config"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/di"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/server"
	"github.com/shdennlin/golang-basic-project-structure/pkg/logger"
)

var (
	configPath = flag.String("config", "./config", "Path to configuration directory")
	envFile    = flag.String("env", "", "Path to .env file (optional)")
)

func main() {
	// Parse command-line flags
	flag.Parse()

	// Initialize logger (console mode for development)
	appLogger := logger.New("info", "console")
	zerologLogger := appLogger.GetZerolog()

	zerologLogger.Info().
		Str("config_path", *configPath).
		Msg("Starting golang-basic-project-structure API server")

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		zerologLogger.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Override logger config from configuration file
	appLogger = logger.New(cfg.Log.Level, cfg.Log.Format)
	zerologLogger = appLogger.GetZerolog()

	zerologLogger.Info().
		Str("log_level", cfg.Log.Level).
		Str("log_format", cfg.Log.Format).
		Str("database_type", cfg.Database.Type).
		Str("storage_type", cfg.Storage.Type).
		Bool("rest_enabled", cfg.Server.REST.Enabled).
		Bool("grpc_enabled", cfg.Server.GRPC.Enabled).
		Bool("graphql_enabled", cfg.Server.GraphQL.Enabled).
		Bool("websocket_enabled", cfg.Server.WebSocket.Enabled).
		Msg("Configuration loaded successfully")

	// Initialize dependency injection container
	container, err := di.NewContainer(cfg, &zerologLogger, appLogger)
	if err != nil {
		zerologLogger.Fatal().Err(err).Msg("Failed to initialize DI container")
	}
	defer func() {
		if err := container.Close(); err != nil {
			zerologLogger.Error().Err(err).Msg("Error closing container")
		}
	}()

	zerologLogger.Info().Msg("DI container initialized successfully")

	// Initialize REST server (if enabled)
	var restServer *server.RESTServer
	if cfg.Server.REST.Enabled {
		restServer = server.NewRESTServer(cfg, container, &zerologLogger)
		zerologLogger.Info().
			Str("host", cfg.Server.REST.Host).
			Int("port", cfg.Server.REST.Port).
			Msg("REST server initialized")
	}

	// Initialize gRPC server (if enabled)
	var grpcServer *server.GRPCServer
	if cfg.Server.GRPC.Enabled {
		grpcServer = server.NewGRPCServer(cfg, container, &zerologLogger)
		zerologLogger.Info().
			Str("host", cfg.Server.GRPC.Host).
			Int("port", cfg.Server.GRPC.Port).
			Msg("gRPC server initialized")
	}

	// Setup signal handling for graceful shutdown
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Start servers in goroutines
	errChan := make(chan error, 1)

	// Start REST server
	if restServer != nil {
		go func() {
			addr := fmt.Sprintf("%s:%d", cfg.Server.REST.Host, cfg.Server.REST.Port)
			zerologLogger.Info().
				Str("addr", addr).
				Msg("Starting REST API server")

			if err := restServer.Start(addr); err != nil {
				errChan <- fmt.Errorf("REST server error: %w", err)
			}
		}()
	}

	// Start gRPC server
	if grpcServer != nil {
		go func() {
			addr := fmt.Sprintf("%s:%d", cfg.Server.GRPC.Host, cfg.Server.GRPC.Port)
			zerologLogger.Info().
				Str("addr", addr).
				Msg("Starting gRPC API server")

			if err := grpcServer.Start(addr); err != nil {
				errChan <- fmt.Errorf("gRPC server error: %w", err)
			}
		}()
	}

	// TODO: Add GraphQL and WebSocket servers if needed in future phases

	zerologLogger.Info().Msg("All enabled servers started successfully")
	zerologLogger.Info().Msg("Press Ctrl+C to gracefully shutdown")

	// Wait for shutdown signal or error
	select {
	case sig := <-signalChan:
		zerologLogger.Info().
			Str("signal", sig.String()).
			Msg("Shutdown signal received, starting graceful shutdown")

	case err := <-errChan:
		zerologLogger.Error().Err(err).Msg("Server error occurred")
	}

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	zerologLogger.Info().Msg("Shutting down servers...")

	// Shutdown REST server
	if restServer != nil {
		if err := restServer.Shutdown(shutdownCtx); err != nil {
			zerologLogger.Error().Err(err).Msg("Error shutting down REST server")
		} else {
			zerologLogger.Info().Msg("REST server shutdown complete")
		}
	}

	// Shutdown gRPC server
	if grpcServer != nil {
		if err := grpcServer.Shutdown(shutdownCtx); err != nil {
			zerologLogger.Error().Err(err).Msg("Error shutting down gRPC server")
		} else {
			zerologLogger.Info().Msg("gRPC server shutdown complete")
		}
	}

	// TODO: Shutdown GraphQL and WebSocket servers if needed in future phases

	zerologLogger.Info().Msg("Graceful shutdown completed successfully")
}
