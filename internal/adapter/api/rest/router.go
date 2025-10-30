package rest

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"

	"github.com/shdennlin/golang-basic-project-structure/internal/adapter/api/rest/handler"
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

	// CORS middleware
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:*", "http://127.0.0.1:*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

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

		// TODO: Add auth routes (login, register, refresh) in Phase 4
		// r.Route("/auth", func(r chi.Router) {
		//     authHandler := handler.NewAuthHandler(container)
		//     r.Post("/login", authHandler.Login)
		//     r.Post("/register", authHandler.Register)
		//     r.Post("/refresh", authHandler.RefreshToken)
		// })

		// TODO: Add protected user routes in Phase 4
		// r.Route("/users", func(r chi.Router) {
		//     r.Use(container.GetAuthMiddleware().HTTP) // Require authentication
		//     userHandler := handler.NewUserHandler(container)
		//     r.Get("/me", userHandler.GetMe)
		//     r.Put("/me", userHandler.UpdateMe)
		//     r.Get("/{id}", userHandler.GetByID)
		// })

		// TODO: Add protected task routes in Phase 4
		// r.Route("/tasks", func(r chi.Router) {
		//     r.Use(container.GetAuthMiddleware().HTTP) // Require authentication
		//     taskHandler := handler.NewTaskHandler(container)
		//     r.Get("/", taskHandler.List)
		//     r.Post("/", taskHandler.Create)
		//     r.Get("/{id}", taskHandler.GetByID)
		//     r.Put("/{id}", taskHandler.Update)
		//     r.Delete("/{id}", taskHandler.Delete)
		//
		//     // Attachment sub-routes
		//     r.Route("/{taskID}/attachments", func(r chi.Router) {
		//         attachmentHandler := handler.NewAttachmentHandler(container)
		//         r.Get("/", attachmentHandler.List)
		//         r.Post("/", attachmentHandler.Upload)
		//         r.Get("/{id}", attachmentHandler.GetByID)
		//         r.Delete("/{id}", attachmentHandler.Delete)
		//         r.Get("/{id}/download", attachmentHandler.Download)
		//     })
		// })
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
