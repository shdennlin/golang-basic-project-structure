package repository

import (
	"context"
	"io"
	"time"
)

// FileStorage defines the interface for file storage operations.
// Implementations can use MinIO (S3-compatible), local filesystem, AWS S3, or other storage backends.
// All operations use storage keys (paths) to identify files uniquely.
type FileStorage interface {
	// Upload uploads a file to storage at the specified key.
	// key: unique identifier for the file (e.g., "tasks/{uuid}/attachments/{uuid}.pdf")
	// data: file content as a reader (supports streaming for large files)
	// mimeType: MIME type of the file (e.g., "application/pdf", "image/jpeg")
	// Returns error if upload fails or key already exists.
	Upload(ctx context.Context, key string, data io.Reader, mimeType string) error

	// Download retrieves a file from storage by its key.
	// Returns io.ReadCloser for streaming file content. Caller must close the reader.
	// Returns error if file doesn't exist or download fails.
	Download(ctx context.Context, key string) (io.ReadCloser, error)

	// GenerateUploadURL generates a presigned URL for direct client upload.
	// This allows clients to upload files directly to storage without proxying through the server.
	// key: storage key where the file will be uploaded
	// mimeType: expected MIME type of the file
	// expiry: how long the URL remains valid
	// Returns presigned URL string and error.
	GenerateUploadURL(ctx context.Context, key string, mimeType string, expiry time.Duration) (string, error)

	// GenerateDownloadURL generates a presigned URL for direct client download.
	// This allows clients to download files directly from storage without proxying through the server.
	// key: storage key of the file to download
	// expiry: how long the URL remains valid
	// Returns presigned URL string and error.
	GenerateDownloadURL(ctx context.Context, key string, expiry time.Duration) (string, error)

	// Delete removes a file from storage by its key.
	// Returns error if file doesn't exist or deletion fails.
	// Idempotent: deleting a non-existent file may return nil error.
	Delete(ctx context.Context, key string) error
}
