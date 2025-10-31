package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
	appLogger "github.com/shdennlin/golang-basic-project-structure/pkg/logger"
)

// LocalStorage implements the FileStorage interface using local filesystem
type LocalStorage struct {
	basePath string
	baseURL  string
	logger   *appLogger.Logger
}

// LocalStorageConfig holds local storage configuration
type LocalStorageConfig struct {
	BasePath string // Base directory for file storage (e.g., "./storage")
	BaseURL  string // Base URL for generating download URLs (e.g., "http://localhost:8080/files")
}

// NewLocalStorage creates a new local filesystem storage implementation
func NewLocalStorage(cfg LocalStorageConfig, log *appLogger.Logger) (repository.FileStorage, error) {
	// Ensure base path exists
	if err := os.MkdirAll(cfg.BasePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base storage directory: %w", err)
	}

	// Resolve to absolute path
	absPath, err := filepath.Abs(cfg.BasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve absolute path: %w", err)
	}

	log.Info("Local storage initialized successfully")
	log.WithFields(map[string]interface{}{
		"base_path": absPath,
		"base_url":  cfg.BaseURL,
	}).Debug("Local storage configuration")

	return &LocalStorage{
		basePath: absPath,
		baseURL:  cfg.BaseURL,
		logger:   log,
	}, nil
}

// Upload uploads a file to the local filesystem
func (l *LocalStorage) Upload(ctx context.Context, key string, data io.Reader, mimeType string) error {
	// Build full file path
	fullPath := filepath.Join(l.basePath, key)

	// Ensure parent directory exists
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Check if file already exists
	if _, err := os.Stat(fullPath); err == nil {
		return fmt.Errorf("file already exists at key: %s", key)
	}

	// Create file
	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy data to file
	written, err := io.Copy(file, data)
	if err != nil {
		// Clean up partial file on error
		os.Remove(fullPath)
		return fmt.Errorf("failed to write file: %w", err)
	}

	l.logger.WithFields(map[string]interface{}{
		"key":       key,
		"size":      written,
		"mime_type": mimeType,
	}).Debug("File uploaded successfully")

	return nil
}

// Download retrieves a file from the local filesystem
func (l *LocalStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	// Build full file path
	fullPath := filepath.Join(l.basePath, key)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file not found: %s", key)
	}

	// Open file
	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	l.logger.WithFields(map[string]interface{}{
		"key": key,
	}).Debug("File downloaded successfully")

	return file, nil
}

// GenerateUploadURL generates a presigned URL for direct upload
// Note: For local storage, this returns a relative path since presigned URLs
// require server-side handling. In a real implementation, you'd use a token-based approach.
func (l *LocalStorage) GenerateUploadURL(ctx context.Context, key string, mimeType string, expiry time.Duration) (string, error) {
	// For local storage, we return a URL that the server will handle
	// In production, this would include authentication tokens
	uploadURL := fmt.Sprintf("%s/upload?key=%s&mime=%s&expires=%d",
		l.baseURL,
		url.QueryEscape(key),
		url.QueryEscape(mimeType),
		time.Now().Add(expiry).Unix(),
	)

	l.logger.WithFields(map[string]interface{}{
		"key":    key,
		"expiry": expiry,
	}).Debug("Generated upload URL")

	return uploadURL, nil
}

// GenerateDownloadURL generates a presigned URL for direct download
func (l *LocalStorage) GenerateDownloadURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	// For local storage, we return a direct file URL
	// In production, this would include authentication tokens
	downloadURL := fmt.Sprintf("%s/download/%s?expires=%d",
		l.baseURL,
		url.PathEscape(key),
		time.Now().Add(expiry).Unix(),
	)

	l.logger.WithFields(map[string]interface{}{
		"key":    key,
		"expiry": expiry,
	}).Debug("Generated download URL")

	return downloadURL, nil
}

// Delete removes a file from the local filesystem
func (l *LocalStorage) Delete(ctx context.Context, key string) error {
	// Build full file path
	fullPath := filepath.Join(l.basePath, key)

	// Check if file exists
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		// Idempotent: return success if file doesn't exist
		l.logger.WithFields(map[string]interface{}{
			"key": key,
		}).Debug("File does not exist, treating delete as successful")
		return nil
	}

	// Remove file
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	l.logger.WithFields(map[string]interface{}{
		"key": key,
	}).Debug("File deleted successfully")

	// Clean up empty parent directories
	l.cleanupEmptyDirs(filepath.Dir(fullPath))

	return nil
}

// cleanupEmptyDirs removes empty parent directories up to basePath
func (l *LocalStorage) cleanupEmptyDirs(dir string) {
	// Don't remove the base path itself
	if dir == l.basePath || !filepath.HasPrefix(dir, l.basePath) {
		return
	}

	// Check if directory is empty
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) > 0 {
		return
	}

	// Remove empty directory
	if err := os.Remove(dir); err != nil {
		l.logger.WithError(err).WithFields(map[string]interface{}{
			"dir": dir,
		}).Debug("Failed to remove empty directory")
		return
	}

	// Recursively clean parent directories
	l.cleanupEmptyDirs(filepath.Dir(dir))
}

// GetBasePath returns the base path for local storage (useful for testing)
func (l *LocalStorage) GetBasePath() string {
	return l.basePath
}

// ListFiles lists all files with a given prefix
func (l *LocalStorage) ListFiles(prefix string) ([]string, error) {
	var files []string
	searchPath := filepath.Join(l.basePath, prefix)

	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() {
			// Get relative path from base
			relPath, err := filepath.Rel(l.basePath, path)
			if err != nil {
				return err
			}
			files = append(files, relPath)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	return files, nil
}
