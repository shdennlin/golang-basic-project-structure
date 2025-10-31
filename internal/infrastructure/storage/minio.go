package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	appLogger "github.com/shdennlin/golang-basic-project-structure/pkg/logger"
)

// MinIOConfig holds MinIO connection configuration
type MinIOConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	BucketName      string
	UseSSL          bool
	Region          string
}

// MinIOClient wraps the MinIO client with additional configuration
type MinIOClient struct {
	client     *minio.Client
	bucketName string
	region     string
	logger     *appLogger.Logger
}

// NewMinIOClient creates a new MinIO client and ensures the bucket exists
func NewMinIOClient(cfg MinIOConfig, log *appLogger.Logger) (*MinIOClient, error) {
	// Initialize MinIO client
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create minio client: %w", err)
	}

	minioClient := &MinIOClient{
		client:     client,
		bucketName: cfg.BucketName,
		region:     cfg.Region,
		logger:     log,
	}

	// Ensure bucket exists
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := minioClient.ensureBucketExists(ctx); err != nil {
		return nil, fmt.Errorf("failed to ensure bucket exists: %w", err)
	}

	log.Info("MinIO client initialized successfully")
	log.WithFields(map[string]interface{}{
		"endpoint": cfg.Endpoint,
		"bucket":   cfg.BucketName,
		"region":   cfg.Region,
		"use_ssl":  cfg.UseSSL,
	}).Debug("MinIO client configuration")

	return minioClient, nil
}

// ensureBucketExists checks if the bucket exists and creates it if not
func (m *MinIOClient) ensureBucketExists(ctx context.Context) error {
	exists, err := m.client.BucketExists(ctx, m.bucketName)
	if err != nil {
		return fmt.Errorf("failed to check if bucket exists: %w", err)
	}

	if !exists {
		m.logger.WithFields(map[string]interface{}{
			"bucket": m.bucketName,
			"region": m.region,
		}).Info("Creating bucket...")

		err = m.client.MakeBucket(ctx, m.bucketName, minio.MakeBucketOptions{
			Region: m.region,
		})
		if err != nil {
			return fmt.Errorf("failed to create bucket: %w", err)
		}

		m.logger.Info("Bucket created successfully")
	} else {
		m.logger.Debug("Bucket already exists")
	}

	return nil
}

// GetClient returns the underlying MinIO client for advanced operations
func (m *MinIOClient) GetClient() *minio.Client {
	return m.client
}

// GetBucketName returns the configured bucket name
func (m *MinIOClient) GetBucketName() string {
	return m.bucketName
}

// HealthCheck performs a health check on the MinIO service
func (m *MinIOClient) HealthCheck(ctx context.Context) error {
	_, err := m.client.ListBuckets(ctx)
	if err != nil {
		return fmt.Errorf("minio health check failed: %w", err)
	}
	return nil
}

// ListObjects lists objects in the bucket with a given prefix
func (m *MinIOClient) ListObjects(ctx context.Context, prefix string) ([]minio.ObjectInfo, error) {
	var objects []minio.ObjectInfo

	objectCh := m.client.ListObjects(ctx, m.bucketName, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	for object := range objectCh {
		if object.Err != nil {
			return nil, fmt.Errorf("error listing objects: %w", object.Err)
		}
		objects = append(objects, object)
	}

	return objects, nil
}

// GetObjectInfo retrieves metadata about an object
func (m *MinIOClient) GetObjectInfo(ctx context.Context, objectName string) (minio.ObjectInfo, error) {
	info, err := m.client.StatObject(ctx, m.bucketName, objectName, minio.StatObjectOptions{})
	if err != nil {
		return minio.ObjectInfo{}, fmt.Errorf("failed to get object info: %w", err)
	}
	return info, nil
}

// SetBucketPolicy sets the access policy for the bucket
func (m *MinIOClient) SetBucketPolicy(ctx context.Context, policy string) error {
	err := m.client.SetBucketPolicy(ctx, m.bucketName, policy)
	if err != nil {
		return fmt.Errorf("failed to set bucket policy: %w", err)
	}

	m.logger.WithFields(map[string]interface{}{
		"bucket": m.bucketName,
	}).Info("Bucket policy updated")

	return nil
}

// GetBucketPolicy retrieves the current bucket policy
func (m *MinIOClient) GetBucketPolicy(ctx context.Context) (string, error) {
	policy, err := m.client.GetBucketPolicy(ctx, m.bucketName)
	if err != nil {
		return "", fmt.Errorf("failed to get bucket policy: %w", err)
	}
	return policy, nil
}
