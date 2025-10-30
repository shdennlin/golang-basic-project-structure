package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/storage"
	appLogger "github.com/shdennlin/golang-basic-project-structure/pkg/logger"
)

// MinIOStorage implements the FileStorage interface using MinIO (S3-compatible object storage)
type MinIOStorage struct {
	client     *storage.MinIOClient
	bucketName string
	logger     *appLogger.Logger
}

// NewMinIOStorage creates a new MinIO storage implementation
func NewMinIOStorage(client *storage.MinIOClient, log *appLogger.Logger) repository.FileStorage {
	return &MinIOStorage{
		client:     client,
		bucketName: client.GetBucketName(),
		logger:     log,
	}
}

// Upload uploads a file to MinIO storage at the specified key
func (s *MinIOStorage) Upload(ctx context.Context, key string, data io.Reader, mimeType string) error {
	// Use -1 for size to indicate unknown length (streaming upload)
	info, err := s.client.GetClient().PutObject(
		ctx,
		s.bucketName,
		key,
		data,
		-1, // Unknown size - MinIO will stream
		minio.PutObjectOptions{
			ContentType: mimeType,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to upload file to MinIO: %w", err)
	}

	s.logger.WithFields(map[string]interface{}{
		"bucket": s.bucketName,
		"key":    key,
		"size":   info.Size,
		"etag":   info.ETag,
	}).Debug("File uploaded to MinIO successfully")

	return nil
}

// Download retrieves a file from MinIO storage by its key
func (s *MinIOStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	object, err := s.client.GetClient().GetObject(
		ctx,
		s.bucketName,
		key,
		minio.GetObjectOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to download file from MinIO: %w", err)
	}

	// Verify object exists by getting stat (this also validates the key)
	_, err = object.Stat()
	if err != nil {
		object.Close()
		return nil, fmt.Errorf("file not found in MinIO: %w", err)
	}

	s.logger.WithFields(map[string]interface{}{
		"bucket": s.bucketName,
		"key":    key,
	}).Debug("File downloaded from MinIO successfully")

	return object, nil
}

// GenerateUploadURL generates a presigned URL for direct client upload
func (s *MinIOStorage) GenerateUploadURL(ctx context.Context, key string, mimeType string, expiry time.Duration) (string, error) {
	// Create presigned PUT URL with expiry
	url, err := s.client.GetClient().PresignedPutObject(
		ctx,
		s.bucketName,
		key,
		expiry,
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate upload URL: %w", err)
	}

	s.logger.WithFields(map[string]interface{}{
		"bucket":    s.bucketName,
		"key":       key,
		"mime_type": mimeType,
		"expiry":    expiry,
	}).Debug("Generated presigned upload URL")

	return url.String(), nil
}

// GenerateDownloadURL generates a presigned URL for direct client download
func (s *MinIOStorage) GenerateDownloadURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	// Create presigned GET URL with expiry
	url, err := s.client.GetClient().PresignedGetObject(
		ctx,
		s.bucketName,
		key,
		expiry,
		nil, // No additional request parameters
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate download URL: %w", err)
	}

	s.logger.WithFields(map[string]interface{}{
		"bucket": s.bucketName,
		"key":    key,
		"expiry": expiry,
	}).Debug("Generated presigned download URL")

	return url.String(), nil
}

// Delete removes a file from MinIO storage by its key
func (s *MinIOStorage) Delete(ctx context.Context, key string) error {
	err := s.client.GetClient().RemoveObject(
		ctx,
		s.bucketName,
		key,
		minio.RemoveObjectOptions{},
	)
	if err != nil {
		return fmt.Errorf("failed to delete file from MinIO: %w", err)
	}

	s.logger.WithFields(map[string]interface{}{
		"bucket": s.bucketName,
		"key":    key,
	}).Debug("File deleted from MinIO successfully")

	return nil
}

// HealthCheck performs a health check on the MinIO storage
func (s *MinIOStorage) HealthCheck(ctx context.Context) error {
	return s.client.HealthCheck(ctx)
}
