package di

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	mongoRepo "github.com/shdennlin/golang-basic-project-structure/internal/adapter/repository/mongodb"
	pgRepo "github.com/shdennlin/golang-basic-project-structure/internal/adapter/repository/postgres"
	storageRepo "github.com/shdennlin/golang-basic-project-structure/internal/adapter/repository/storage"
	"github.com/shdennlin/golang-basic-project-structure/internal/application/service"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/config"
	infraStorage "github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/storage"
	"github.com/shdennlin/golang-basic-project-structure/pkg/jwt"
	appLogger "github.com/shdennlin/golang-basic-project-structure/pkg/logger"
	"github.com/shdennlin/golang-basic-project-structure/pkg/middleware"
)

// Container holds all application dependencies
type Container struct {
	// Configuration
	Config *config.Config

	// Infrastructure
	Logger      *zerolog.Logger
	AppLogger   *appLogger.Logger
	DB          *gorm.DB
	MongoDB     *mongo.Client
	MinIOClient *infraStorage.MinIOClient
	JWTManager  *jwt.Manager

	// Repositories
	UserRepo       repository.UserRepository
	TaskRepo       repository.TaskRepository
	AttachmentRepo repository.AttachmentRepository
	FileStorage    repository.FileStorage

	// Services
	UserService       *service.UserService
	TaskService       *service.TaskService
	AttachmentService *service.AttachmentService

	// Middleware
	AuthMiddleware     *middleware.AuthMiddleware
	MetricsMiddleware  *middleware.MetricsMiddleware
	TracingMiddleware  *middleware.TracingMiddleware
	RecoveryMiddleware *middleware.RecoveryMiddleware

	// Helpers
	MetricsCollector *middleware.MetricsCollector
	TracingHelper    *middleware.TracingHelper
	SafeExecution    *middleware.SafeExecution
}

// NewContainer creates and initializes a new Container
func NewContainer(cfg *config.Config, logger *zerolog.Logger, appLogger *appLogger.Logger) (*Container, error) {
	c := &Container{
		Config:    cfg,
		Logger:    logger,
		AppLogger: appLogger,
	}

	// Initialize infrastructure components
	if err := c.initInfrastructure(); err != nil {
		return nil, fmt.Errorf("failed to initialize infrastructure: %w", err)
	}

	// Initialize repositories
	if err := c.initRepositories(); err != nil {
		return nil, fmt.Errorf("failed to initialize repositories: %w", err)
	}

	// Initialize observability helpers (before services need them)
	if err := c.initObservability(); err != nil {
		return nil, fmt.Errorf("failed to initialize observability: %w", err)
	}

	// Initialize services
	if err := c.initServices(); err != nil {
		return nil, fmt.Errorf("failed to initialize services: %w", err)
	}

	// Initialize middleware
	if err := c.initMiddleware(); err != nil {
		return nil, fmt.Errorf("failed to initialize middleware: %w", err)
	}

	return c, nil
}

// initInfrastructure initializes infrastructure components (database, JWT, etc.)
func (c *Container) initInfrastructure() error {
	// Initialize JWT Manager
	c.JWTManager = jwt.NewManager(
		c.Config.JWT.Secret,
		c.Config.JWT.Issuer,
		c.Config.JWT.Expiration,
		c.Config.JWT.RefreshExp,
	)
	c.Logger.Info().Msg("JWT Manager initialized")

	// Initialize database based on configuration
	switch c.Config.Database.Type {
	case "postgres":
		if err := c.initPostgres(); err != nil {
			return fmt.Errorf("failed to initialize PostgreSQL: %w", err)
		}
		c.Logger.Info().Msg("PostgreSQL database initialized")

	case "mongodb":
		if err := c.initMongoDB(); err != nil {
			return fmt.Errorf("failed to initialize MongoDB: %w", err)
		}
		c.Logger.Info().Msg("MongoDB database initialized")

	case "sqlite":
		if err := c.initSQLite(); err != nil {
			return fmt.Errorf("failed to initialize SQLite: %w", err)
		}
		c.Logger.Info().Msg("SQLite database initialized")

	default:
		return fmt.Errorf("unsupported database type: %s", c.Config.Database.Type)
	}

	return nil
}

// initPostgres initializes PostgreSQL database connection
func (c *Container) initPostgres() error {
	// Build DSN
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Config.Database.Postgres.Host,
		c.Config.Database.Postgres.Port,
		c.Config.Database.Postgres.User,
		c.Config.Database.Postgres.Password,
		c.Config.Database.Postgres.Database,
		c.Config.Database.Postgres.SSLMode,
	)

	// Open database connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: nil, // TODO: Integrate with zerolog
	})
	if err != nil {
		return fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxOpenConns(c.Config.Database.Postgres.MaxOpenConns)
	sqlDB.SetMaxIdleConns(c.Config.Database.Postgres.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(c.Config.Database.Postgres.ConnMaxLifetime)

	// Verify connection
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	c.DB = db
	return nil
}

// initMongoDB initializes MongoDB database connection
func (c *Container) initMongoDB() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(c.Config.Database.MongoDB.URI))
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	c.MongoDB = client
	return nil
}

// initSQLite initializes SQLite database connection
func (c *Container) initSQLite() error {
	// Open database connection
	db, err := gorm.Open(sqlite.Open(c.Config.Database.SQLite.Path), &gorm.Config{
		Logger: nil, // TODO: Integrate with zerolog
	})
	if err != nil {
		return fmt.Errorf("failed to connect to SQLite: %w", err)
	}

	c.DB = db
	return nil
}

// initRepositories initializes repository implementations based on configuration
func (c *Container) initRepositories() error {
	switch c.Config.Database.Type {
	case "postgres", "sqlite":
		// Use PostgreSQL/SQLite repositories (both use GORM)
		c.UserRepo = pgRepo.NewPostgresUserRepository(c.DB)
		c.TaskRepo = pgRepo.NewPostgresTaskRepository(c.DB)
		c.AttachmentRepo = pgRepo.NewPostgresAttachmentRepository(c.DB)
		c.Logger.Info().Msg("PostgreSQL/SQLite repositories initialized")

	case "mongodb":
		// Use MongoDB repositories
		db := c.MongoDB.Database(c.Config.Database.MongoDB.Database)
		c.UserRepo = mongoRepo.NewMongoUserRepository(db)
		c.TaskRepo = mongoRepo.NewMongoTaskRepository(db)
		c.Logger.Info().Msg("MongoDB repositories initialized")

		// Note: AttachmentRepo for MongoDB needs to be implemented
		// For now, using PostgreSQL AttachmentRepo will cause an error
		// This is a known limitation - in production, implement MongoDB AttachmentRepo
		return fmt.Errorf("MongoDB AttachmentRepository not yet implemented")

	default:
		return fmt.Errorf("unsupported database type: %s", c.Config.Database.Type)
	}

	// Initialize file storage
	switch c.Config.Storage.Type {
	case "minio":
		// Create MinIO client
		minioClient, err := infraStorage.NewMinIOClient(
			infraStorage.MinIOConfig{
				Endpoint:        c.Config.Storage.MinIO.Endpoint,
				AccessKeyID:     c.Config.Storage.MinIO.AccessKey,
				SecretAccessKey: c.Config.Storage.MinIO.SecretKey,
				BucketName:      c.Config.Storage.MinIO.Bucket,
				UseSSL:          c.Config.Storage.MinIO.UseSSL,
				Region:          c.Config.Storage.MinIO.Region,
			},
			c.AppLogger,
		)
		if err != nil {
			return fmt.Errorf("failed to initialize MinIO client: %w", err)
		}
		c.MinIOClient = minioClient

		// Create file storage wrapper
		c.FileStorage = storageRepo.NewMinIOStorage(minioClient, c.AppLogger)
		c.Logger.Info().Msg("MinIO file storage initialized")

	case "local":
		// Initialize local storage
		localStorage, err := storageRepo.NewLocalStorage(
			storageRepo.LocalStorageConfig{
				BasePath: c.Config.Storage.Local.BasePath,
				BaseURL:  fmt.Sprintf("http://%s:%d/files", c.Config.Server.REST.Host, c.Config.Server.REST.Port),
			},
			c.AppLogger,
		)
		if err != nil {
			return fmt.Errorf("failed to initialize local storage: %w", err)
		}
		c.FileStorage = localStorage
		c.Logger.Info().Msg("Local file storage initialized")

	default:
		return fmt.Errorf("unsupported storage type: %s", c.Config.Storage.Type)
	}

	return nil
}

// initServices initializes application services
// initObservability initializes observability helpers needed by services
func (c *Container) initObservability() error {
	serviceName := "golang-basic-project-structure"

	// Metrics Collector (for business metrics)
	c.MetricsCollector = middleware.NewMetricsCollector("golang_basic_project")
	c.Logger.Info().Msg("MetricsCollector initialized")

	// Tracing Helper (for service-level tracing)
	c.TracingHelper = middleware.NewTracingHelper(serviceName)
	c.Logger.Info().Msg("TracingHelper initialized")

	// Safe Execution (for error handling)
	c.SafeExecution = middleware.NewSafeExecution(c.Logger)
	c.Logger.Info().Msg("SafeExecution initialized")

	return nil
}

func (c *Container) initServices() error {
	// User Service
	c.UserService = service.NewUserService(
		c.UserRepo,
		c.AppLogger,
		c.MetricsCollector,
		c.TracingHelper,
	)
	c.Logger.Info().Msg("UserService initialized")

	// Task Service
	c.TaskService = service.NewTaskService(c.TaskRepo, c.UserRepo)
	c.Logger.Info().Msg("TaskService initialized")

	// Attachment Service
	c.AttachmentService = service.NewAttachmentService(
		c.AttachmentRepo,
		c.TaskRepo,
		c.FileStorage,
	)
	c.Logger.Info().Msg("AttachmentService initialized")

	return nil
}

// initMiddleware initializes middleware components
func (c *Container) initMiddleware() error {
	// Auth Middleware
	c.AuthMiddleware = middleware.NewAuthMiddleware(c.JWTManager)
	c.Logger.Info().Msg("Auth Middleware initialized")

	// Metrics Middleware
	c.MetricsMiddleware = middleware.NewMetricsMiddleware("golang_basic_project")
	c.Logger.Info().Msg("Metrics Middleware initialized")

	// Tracing Middleware
	serviceName := "golang-basic-project-structure"
	c.TracingMiddleware = middleware.NewTracingMiddleware(serviceName)
	c.Logger.Info().Msg("Tracing Middleware initialized")

	// Recovery Middleware
	c.RecoveryMiddleware = middleware.NewRecoveryMiddleware(c.Logger)
	c.Logger.Info().Msg("Recovery Middleware initialized")

	return nil
}

// Close closes all resources held by the container
func (c *Container) Close() error {
	c.Logger.Info().Msg("Closing container resources...")

	var errs []error

	// Close PostgreSQL/SQLite connection
	if c.DB != nil {
		if sqlDB, err := c.DB.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errs = append(errs, fmt.Errorf("failed to close SQL database: %w", err))
			} else {
				c.Logger.Info().Msg("SQL database connection closed")
			}
		}
	}

	// Close MongoDB connection
	if c.MongoDB != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := c.MongoDB.Disconnect(ctx); err != nil {
			errs = append(errs, fmt.Errorf("failed to close MongoDB: %w", err))
		} else {
			c.Logger.Info().Msg("MongoDB connection closed")
		}
	}

	// Return combined errors if any
	if len(errs) > 0 {
		return fmt.Errorf("errors closing container: %v", errs)
	}

	c.Logger.Info().Msg("Container closed successfully")
	return nil
}

// GetUserService returns the UserService
func (c *Container) GetUserService() *service.UserService {
	return c.UserService
}

// GetTaskService returns the TaskService
func (c *Container) GetTaskService() *service.TaskService {
	return c.TaskService
}

// GetAttachmentService returns the AttachmentService
func (c *Container) GetAttachmentService() *service.AttachmentService {
	return c.AttachmentService
}

// GetAuthMiddleware returns the AuthMiddleware
func (c *Container) GetAuthMiddleware() *middleware.AuthMiddleware {
	return c.AuthMiddleware
}

// GetMetricsMiddleware returns the MetricsMiddleware
func (c *Container) GetMetricsMiddleware() *middleware.MetricsMiddleware {
	return c.MetricsMiddleware
}

// GetTracingMiddleware returns the TracingMiddleware
func (c *Container) GetTracingMiddleware() *middleware.TracingMiddleware {
	return c.TracingMiddleware
}

// GetRecoveryMiddleware returns the RecoveryMiddleware
func (c *Container) GetRecoveryMiddleware() *middleware.RecoveryMiddleware {
	return c.RecoveryMiddleware
}

// GetMetricsCollector returns the MetricsCollector
func (c *Container) GetMetricsCollector() *middleware.MetricsCollector {
	return c.MetricsCollector
}

// GetTracingHelper returns the TracingHelper
func (c *Container) GetTracingHelper() *middleware.TracingHelper {
	return c.TracingHelper
}

// GetSafeExecution returns the SafeExecution helper
func (c *Container) GetSafeExecution() *middleware.SafeExecution {
	return c.SafeExecution
}

// GetJWTManager returns the JWT Manager
func (c *Container) GetJWTManager() *jwt.Manager {
	return c.JWTManager
}

// GetLogger returns the logger
func (c *Container) GetLogger() *zerolog.Logger {
	return c.Logger
}

// GetConfig returns the configuration
func (c *Container) GetConfig() *config.Config {
	return c.Config
}

// Health checks the health of all dependencies
func (c *Container) Health(ctx context.Context) map[string]string {
	health := make(map[string]string)

	// Check database health
	switch c.Config.Database.Type {
	case "postgres", "sqlite":
		if c.DB != nil {
			if sqlDB, err := c.DB.DB(); err == nil {
				if err := sqlDB.PingContext(ctx); err == nil {
					health["database"] = "healthy"
				} else {
					health["database"] = fmt.Sprintf("unhealthy: %v", err)
				}
			} else {
				health["database"] = fmt.Sprintf("unhealthy: %v", err)
			}
		} else {
			health["database"] = "not initialized"
		}

	case "mongodb":
		if c.MongoDB != nil {
			if err := c.MongoDB.Ping(ctx, nil); err == nil {
				health["database"] = "healthy"
			} else {
				health["database"] = fmt.Sprintf("unhealthy: %v", err)
			}
		} else {
			health["database"] = "not initialized"
		}
	}

	// Check storage health
	if c.FileStorage != nil {
		health["storage"] = "healthy"
	} else {
		health["storage"] = "not initialized"
	}

	// Check services health
	if c.UserService != nil && c.TaskService != nil && c.AttachmentService != nil {
		health["services"] = "healthy"
	} else {
		health["services"] = "incomplete"
	}

	return health
}
