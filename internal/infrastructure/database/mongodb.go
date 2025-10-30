package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	appLogger "github.com/shdennlin/golang-basic-project-structure/pkg/logger"
)

// MongoConfig holds MongoDB connection configuration
type MongoConfig struct {
	URI              string
	Database         string
	MaxPoolSize      uint64
	MinPoolSize      uint64
	ConnectTimeout   time.Duration
	ServerSelTimeout time.Duration
	SocketTimeout    time.Duration
}

// NewMongoConnection creates a new MongoDB database connection
func NewMongoConnection(cfg MongoConfig, log *appLogger.Logger) (*mongo.Client, *mongo.Database, error) {
	// Create MongoDB client options
	clientOpts := options.Client().
		ApplyURI(cfg.URI).
		SetMaxPoolSize(cfg.MaxPoolSize).
		SetMinPoolSize(cfg.MinPoolSize).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetServerSelectionTimeout(cfg.ServerSelTimeout).
		SetSocketTimeout(cfg.SocketTimeout)

	// Create context with timeout for connection
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	// Verify connection with ping
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer pingCancel()

	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		return nil, nil, fmt.Errorf("failed to ping mongodb: %w", err)
	}

	// Get database handle
	database := client.Database(cfg.Database)

	log.Info("MongoDB connection established successfully")
	log.WithFields(map[string]interface{}{
		"uri":          maskMongoURI(cfg.URI),
		"database":     cfg.Database,
		"max_pool":     cfg.MaxPoolSize,
		"min_pool":     cfg.MinPoolSize,
		"conn_timeout": cfg.ConnectTimeout,
	}).Debug("MongoDB connection pool configured")

	return client, database, nil
}

// CloseMongoConnection closes the MongoDB connection gracefully
func CloseMongoConnection(client *mongo.Client, log *appLogger.Logger) error {
	if client == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Disconnect(ctx); err != nil {
		log.WithError(err).Error("Failed to close MongoDB connection")
		return fmt.Errorf("failed to close mongodb connection: %w", err)
	}

	log.Info("MongoDB connection closed successfully")
	return nil
}

// MongoHealthCheck performs a MongoDB health check
func MongoHealthCheck(ctx context.Context, client *mongo.Client) error {
	if client == nil {
		return fmt.Errorf("mongodb client is nil")
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return fmt.Errorf("mongodb health check failed: %w", err)
	}

	return nil
}

// maskMongoURI masks sensitive information in MongoDB URI for logging
func maskMongoURI(uri string) string {
	// Simple masking - in production, use a proper URI parser
	// This is a basic implementation to avoid logging credentials
	if len(uri) > 10 {
		return uri[:10] + "***"
	}
	return "***"
}

// GetCollection is a helper function to get a collection from the database
func GetCollection(db *mongo.Database, collectionName string) *mongo.Collection {
	return db.Collection(collectionName)
}

// CreateIndexes creates indexes for a collection
func CreateIndexes(ctx context.Context, collection *mongo.Collection, indexes []mongo.IndexModel) error {
	if len(indexes) == 0 {
		return nil
	}

	_, err := collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}
