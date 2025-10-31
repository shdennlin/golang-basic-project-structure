package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/di"
)

// HealthHandler handles health check endpoints
type HealthHandler struct {
	container *di.Container
	logger    *zerolog.Logger
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler(container *di.Container, logger *zerolog.Logger) *HealthHandler {
	return &HealthHandler{
		container: container,
		logger:    logger,
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version,omitempty"`
}

// ReadinessResponse represents the readiness check response
type ReadinessResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Checks    map[string]string `json:"checks"`
}

// Health handles the health check endpoint
// GET /health
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Version:   "1.0.0", // TODO: Get from build info
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error().Err(err).Msg("Failed to encode health response")
	}
}

// Readiness handles the readiness check endpoint
// GET /ready
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	// Perform dependency health checks
	checks := h.container.Health(r.Context())

	// Determine overall status
	status := "ready"
	statusCode := http.StatusOK
	for service, health := range checks {
		if health != "healthy" {
			status = "not_ready"
			statusCode = http.StatusServiceUnavailable
			h.logger.Warn().
				Str("service", service).
				Str("status", health).
				Msg("Service not ready")
		}
	}

	response := ReadinessResponse{
		Status:    status,
		Timestamp: time.Now().UTC(),
		Checks:    checks,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error().Err(err).Msg("Failed to encode readiness response")
	}
}

// Liveness handles the liveness check endpoint
// GET /live
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	// Simple liveness check - if we can respond, we're alive
	response := HealthResponse{
		Status:    "alive",
		Timestamp: time.Now().UTC(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error().Err(err).Msg("Failed to encode liveness response")
	}
}
