package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Storage       StorageConfig       `mapstructure:"storage"`
	Log           LogConfig           `mapstructure:"log"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Observability ObservabilityConfig `mapstructure:"observability"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	REST      RESTConfig      `mapstructure:"rest"`
	GRPC      GRPCConfig      `mapstructure:"grpc"`
	GraphQL   GraphQLConfig   `mapstructure:"graphql"`
	WebSocket WebSocketConfig `mapstructure:"websocket"`
}

// RESTConfig holds REST API server configuration
type RESTConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Port    int    `mapstructure:"port"`
	Host    string `mapstructure:"host"`
}

// GRPCConfig holds gRPC server configuration
type GRPCConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Port    int    `mapstructure:"port"`
	Host    string `mapstructure:"host"`
}

// GraphQLConfig holds GraphQL server configuration
type GraphQLConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	Port           int    `mapstructure:"port"`
	Host           string `mapstructure:"host"`
	PlaygroundPath string `mapstructure:"playground_path"`
}

// WebSocketConfig holds WebSocket server configuration
type WebSocketConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Port    int    `mapstructure:"port"`
	Host    string `mapstructure:"host"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Type     string         `mapstructure:"type"` // postgres, mongodb, sqlite
	Postgres PostgresConfig `mapstructure:"postgres"`
	MongoDB  MongoDBConfig  `mapstructure:"mongodb"`
	SQLite   SQLiteConfig   `mapstructure:"sqlite"`
}

// PostgresConfig holds PostgreSQL configuration
type PostgresConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Database        string        `mapstructure:"database"`
	SSLMode         string        `mapstructure:"sslmode"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// MongoDBConfig holds MongoDB configuration
type MongoDBConfig struct {
	URI      string `mapstructure:"uri"`
	Database string `mapstructure:"database"`
}

// SQLiteConfig holds SQLite configuration
type SQLiteConfig struct {
	Path string `mapstructure:"path"`
}

// StorageConfig holds object storage configuration
type StorageConfig struct {
	Type  string       `mapstructure:"type"` // minio, local
	MinIO MinIOConfig  `mapstructure:"minio"`
	Local LocalConfig  `mapstructure:"local"`
}

// MinIOConfig holds MinIO/S3 configuration
type MinIOConfig struct {
	Endpoint   string `mapstructure:"endpoint"`
	AccessKey  string `mapstructure:"access_key"`
	SecretKey  string `mapstructure:"secret_key"`
	Bucket     string `mapstructure:"bucket"`
	UseSSL     bool   `mapstructure:"use_ssl"`
	Region     string `mapstructure:"region"`
}

// LocalConfig holds local filesystem storage configuration
type LocalConfig struct {
	BasePath string `mapstructure:"base_path"`
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level  string `mapstructure:"level"`  // debug, info, warn, error
	Format string `mapstructure:"format"` // json, console
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret          string        `mapstructure:"secret"`
	ExpirationHours int           `mapstructure:"expiration_hours"`
	RefreshDays     int           `mapstructure:"refresh_days"`
	Issuer          string        `mapstructure:"issuer"`
	Expiration      time.Duration // Computed from ExpirationHours
	RefreshExp      time.Duration // Computed from RefreshDays
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// ObservabilityConfig holds observability and telemetry configuration
type ObservabilityConfig struct {
	ServiceName string       `mapstructure:"service_name"`
	Metrics     MetricsConfig `mapstructure:"metrics"`
	Tracing     TracingConfig `mapstructure:"tracing"`
}

// MetricsConfig holds metrics collection configuration
type MetricsConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	Namespace string `mapstructure:"namespace"`
}

// TracingConfig holds distributed tracing configuration
type TracingConfig struct {
	Enabled      bool    `mapstructure:"enabled"`
	ExporterType string  `mapstructure:"exporter_type"` // jaeger, zipkin, otlp, stdout
	Endpoint     string  `mapstructure:"endpoint"`
	SampleRate   float64 `mapstructure:"sample_rate"` // 0.0 to 1.0 (1.0 = 100%)
}

// Load loads configuration from files and environment variables
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// Set default configuration path
	if configPath == "" {
		configPath = "./config"
	}

	// Configure Viper
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(configPath)
	v.AddConfigPath(".")

	// Enable environment variable override
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Set defaults
	setDefaults(v)

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found, use defaults and environment variables
	}

	// Unmarshal config
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Compute derived values
	cfg.JWT.Expiration = time.Duration(cfg.JWT.ExpirationHours) * time.Hour
	cfg.JWT.RefreshExp = time.Duration(cfg.JWT.RefreshDays) * 24 * time.Hour

	// Validate configuration
	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.rest.enabled", true)
	v.SetDefault("server.rest.port", 8080)
	v.SetDefault("server.rest.host", "0.0.0.0")
	
	v.SetDefault("server.grpc.enabled", true)
	v.SetDefault("server.grpc.port", 9090)
	v.SetDefault("server.grpc.host", "0.0.0.0")
	
	v.SetDefault("server.graphql.enabled", false)
	v.SetDefault("server.graphql.port", 8081)
	v.SetDefault("server.graphql.host", "0.0.0.0")
	v.SetDefault("server.graphql.playground_path", "/playground")
	
	v.SetDefault("server.websocket.enabled", false)
	v.SetDefault("server.websocket.port", 8082)
	v.SetDefault("server.websocket.host", "0.0.0.0")

	// Database defaults
	v.SetDefault("database.type", "postgres")
	v.SetDefault("database.postgres.host", "localhost")
	v.SetDefault("database.postgres.port", 5432)
	v.SetDefault("database.postgres.user", "postgres")
	v.SetDefault("database.postgres.password", "postgres")
	v.SetDefault("database.postgres.database", "taskdb")
	v.SetDefault("database.postgres.sslmode", "disable")
	v.SetDefault("database.postgres.max_open_conns", 25)
	v.SetDefault("database.postgres.max_idle_conns", 5)
	v.SetDefault("database.postgres.conn_max_lifetime", "5m")
	
	v.SetDefault("database.mongodb.uri", "mongodb://localhost:27017")
	v.SetDefault("database.mongodb.database", "taskdb")
	
	v.SetDefault("database.sqlite.path", "./data/taskdb.sqlite")

	// Storage defaults
	v.SetDefault("storage.type", "minio")
	v.SetDefault("storage.minio.endpoint", "localhost:9000")
	v.SetDefault("storage.minio.access_key", "minioadmin")
	v.SetDefault("storage.minio.secret_key", "minioadmin")
	v.SetDefault("storage.minio.bucket", "tasks")
	v.SetDefault("storage.minio.use_ssl", false)
	v.SetDefault("storage.minio.region", "us-east-1")
	
	v.SetDefault("storage.local.base_path", "./uploads")

	// Log defaults
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")

	// JWT defaults
	v.SetDefault("jwt.secret", "change-me-in-production")
	v.SetDefault("jwt.expiration_hours", 24)
	v.SetDefault("jwt.refresh_days", 7)
	v.SetDefault("jwt.issuer", "golang-basic-project-structure")

	// Redis defaults
	v.SetDefault("redis.enabled", false)
	v.SetDefault("redis.host", "localhost")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)

	// Observability defaults
	v.SetDefault("observability.service_name", "golang-basic-project-structure")
	v.SetDefault("observability.metrics.enabled", true)
	v.SetDefault("observability.metrics.namespace", "task_api")
	v.SetDefault("observability.tracing.enabled", true)
	v.SetDefault("observability.tracing.exporter_type", "stdout") // stdout for development, jaeger/otlp for production
	v.SetDefault("observability.tracing.endpoint", "")             // Empty for stdout, set for jaeger/otlp
	v.SetDefault("observability.tracing.sample_rate", 1.0)         // 100% sampling in development
}

// validate validates configuration values
func validate(cfg *Config) error {
	// Validate database type
	if cfg.Database.Type != "postgres" && cfg.Database.Type != "mongodb" && cfg.Database.Type != "sqlite" {
		return fmt.Errorf("invalid database type: %s (must be postgres, mongodb, or sqlite)", cfg.Database.Type)
	}

	// Validate storage type
	if cfg.Storage.Type != "minio" && cfg.Storage.Type != "local" {
		return fmt.Errorf("invalid storage type: %s (must be minio or local)", cfg.Storage.Type)
	}

	// Validate log level
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true, "fatal": true}
	if !validLevels[cfg.Log.Level] {
		return fmt.Errorf("invalid log level: %s", cfg.Log.Level)
	}

	// Validate log format
	if cfg.Log.Format != "json" && cfg.Log.Format != "console" {
		return fmt.Errorf("invalid log format: %s (must be json or console)", cfg.Log.Format)
	}

	// Validate JWT secret
	if cfg.JWT.Secret == "change-me-in-production" {
		// Warning only, not an error
		fmt.Println("WARNING: Using default JWT secret. Change this in production!")
	}

	// Validate at least one server is enabled
	if !cfg.Server.REST.Enabled && !cfg.Server.GRPC.Enabled && !cfg.Server.GraphQL.Enabled && !cfg.Server.WebSocket.Enabled {
		return fmt.Errorf("at least one server interface must be enabled")
	}

	// Validate tracing exporter type
	validExporters := map[string]bool{"stdout": true, "jaeger": true, "zipkin": true, "otlp": true}
	if cfg.Observability.Tracing.Enabled && !validExporters[cfg.Observability.Tracing.ExporterType] {
		return fmt.Errorf("invalid tracing exporter type: %s (must be stdout, jaeger, zipkin, or otlp)", cfg.Observability.Tracing.ExporterType)
	}

	// Validate tracing sample rate
	if cfg.Observability.Tracing.SampleRate < 0.0 || cfg.Observability.Tracing.SampleRate > 1.0 {
		return fmt.Errorf("invalid tracing sample rate: %f (must be between 0.0 and 1.0)", cfg.Observability.Tracing.SampleRate)
	}

	return nil
}
