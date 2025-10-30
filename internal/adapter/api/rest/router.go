package rest

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"

	"github.com/shdennlin/golang-basic-project-structure/internal/adapter/api/rest/handler"
	restmiddleware "github.com/shdennlin/golang-basic-project-structure/internal/adapter/api/rest/middleware"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/di"
)

// NewRouter creates and configures the Chi router with all routes and middleware
func NewRouter(container *di.Container, logger *zerolog.Logger) http.Handler {
	r := chi.NewRouter()

	// ========================================
	// Global Middleware (applied to all routes)
	// ========================================

	// Request ID middleware (built-in Chi)
	r.Use(middleware.RequestID)

	// Real IP middleware (built-in Chi)
	r.Use(middleware.RealIP)

	// Request logger middleware (built-in Chi)
	r.Use(middleware.Logger)

	// Recovery middleware (panic recovery)
	r.Use(container.GetRecoveryMiddleware().HTTP)

	// Metrics middleware (Prometheus)
	r.Use(container.GetMetricsMiddleware().HTTP)

	// Tracing middleware (OpenTelemetry)
	r.Use(container.GetTracingMiddleware().HTTP)

	// Timeout middleware (30 seconds)
	r.Use(middleware.Timeout(30 * time.Second))

	// CORS middleware (using custom CORS middleware)
	r.Use(restmiddleware.NewCORSMiddleware([]string{"http://localhost:*", "http://127.0.0.1:*"}))

	// Compress responses (gzip)
	r.Use(middleware.Compress(5))

	// ========================================
	// Health Check Routes (no API prefix)
	// ========================================

	healthHandler := handler.NewHealthHandler(container, logger)

	r.Get("/health", healthHandler.Health)
	r.Get("/ready", healthHandler.Readiness)
	r.Get("/live", healthHandler.Liveness)

	// Metrics endpoint (Prometheus)
	r.Handle("/metrics", promhttp.Handler())

	// ========================================
	// API Routes (v1)
	// ========================================

	r.Route("/api/v1", func(r chi.Router) {
		// Health endpoints under /api/v1 as well
		r.Get("/health", healthHandler.Health)
		r.Get("/ready", healthHandler.Readiness)
		r.Get("/live", healthHandler.Liveness)

		// ========================================
		// Public Auth Routes (no authentication required)
		// ========================================
		r.Route("/auth", func(r chi.Router) {
			authHandler := handler.NewAuthHandler(
				container.GetUserService(),
				container.GetConfig().JWT.Secret,
				logger,
			)
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
		})

		// ========================================
		// Protected User Routes (authentication required)
		// ========================================
		r.Route("/users", func(r chi.Router) {
			// Apply authentication middleware to all user routes
			authMiddleware := restmiddleware.NewAuthMiddleware(container.GetConfig().JWT.Secret, logger)
			r.Use(authMiddleware.Handler)

			userHandler := handler.NewUserHandler(container.GetUserService(), logger)

			r.Get("/", userHandler.ListUsers)
			r.Get("/{id}", userHandler.GetUser)
			r.Patch("/{id}", userHandler.UpdateUser)
			r.Delete("/{id}", userHandler.DeleteUser)
		})

		// ========================================
		// Protected Task Routes (authentication required)
		// ========================================
		r.Route("/tasks", func(r chi.Router) {
			// Apply authentication middleware to all task routes
			authMiddleware := restmiddleware.NewAuthMiddleware(container.GetConfig().JWT.Secret, logger)
			r.Use(authMiddleware.Handler)

			taskHandler := handler.NewTaskHandler(container.GetTaskService(), logger)

			r.Get("/", taskHandler.ListTasks)
			r.Post("/", taskHandler.CreateTask)
			r.Get("/{id}", taskHandler.GetTask)
			r.Patch("/{id}", taskHandler.UpdateTask)
			r.Delete("/{id}", taskHandler.DeleteTask)

			// Attachment sub-routes for tasks
			r.Route("/{taskId}/attachments", func(r chi.Router) {
				attachmentHandler := handler.NewAttachmentHandler(container.GetAttachmentService(), logger)

				r.Get("/", attachmentHandler.ListAttachments)
				r.Post("/", attachmentHandler.UploadAttachment)
			})
		})

		// ========================================
		// Protected Attachment Routes (authentication required)
		// ========================================
		r.Route("/attachments", func(r chi.Router) {
			// Apply authentication middleware
			authMiddleware := restmiddleware.NewAuthMiddleware(container.GetConfig().JWT.Secret, logger)
			r.Use(authMiddleware.Handler)

			attachmentHandler := handler.NewAttachmentHandler(container.GetAttachmentService(), logger)

			r.Get("/{id}", attachmentHandler.GetAttachment)
			r.Get("/{id}/download", attachmentHandler.DownloadAttachment)
			r.Delete("/{id}", attachmentHandler.DeleteAttachment)
		})
	})

	// ========================================
	// Not Found Handler
	// ========================================

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"route not found","status":404}`))
	})

	// ========================================
	// Method Not Allowed Handler
	// ========================================

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte(`{"error":"method not allowed","status":405}`))
	})

	logger.Info().Msg("Chi router configured with all middleware and routes")

	return r
}
