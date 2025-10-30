package model

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Attachment represents a file attachment entity
type Attachment struct {
	ID         uuid.UUID
	TaskID     uuid.UUID
	FileName   string
	FileSize   int64
	MimeType   string
	StorageKey string
	UploadedBy uuid.UUID
	CreatedAt  time.Time
}

const (
	maxFileSize           = 10 * 1024 * 1024 // 10MB
	maxAttachmentsPerTask = 10
)

// AllowedMimeTypes defines the allowed file types
var AllowedMimeTypes = map[string]bool{
	"image/jpeg":         true,
	"image/png":          true,
	"image/gif":          true,
	"image/webp":         true,
	"application/pdf":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"application/vnd.ms-excel": true,
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": true,
	"text/plain":    true,
	"text/markdown": true,
}

// NewAttachment creates a new Attachment
func NewAttachment(taskID, uploadedBy uuid.UUID, fileName string, fileSize int64, mimeType string) (*Attachment, error) {
	// Validate file name
	if len(fileName) < 1 || len(fileName) > 255 {
		return nil, ErrInvalidFileName
	}

	// Validate file size
	if fileSize <= 0 || fileSize > maxFileSize {
		return nil, ErrInvalidFileSize
	}

	// Validate MIME type
	if !AllowedMimeTypes[mimeType] {
		return nil, ErrInvalidMimeType
	}

	// Generate storage key
	storageKey := generateStorageKey(taskID, fileName)

	return &Attachment{
		ID:         uuid.New(),
		TaskID:     taskID,
		FileName:   fileName,
		FileSize:   fileSize,
		MimeType:   mimeType,
		StorageKey: storageKey,
		UploadedBy: uploadedBy,
		CreatedAt:  time.Now(),
	}, nil
}

// generateStorageKey generates a unique storage key for the file
func generateStorageKey(taskID uuid.UUID, fileName string) string {
	ext := filepath.Ext(fileName)
	id := uuid.New().String()
	return fmt.Sprintf("tasks/%s/attachments/%s%s", taskID.String(), id, ext)
}

// IsImage checks if the attachment is an image
func (a *Attachment) IsImage() bool {
	return strings.HasPrefix(a.MimeType, "image/")
}

// IsPDF checks if the attachment is a PDF
func (a *Attachment) IsPDF() bool {
	return a.MimeType == "application/pdf"
}

// IsDocument checks if the attachment is a document
func (a *Attachment) IsDocument() bool {
	return strings.Contains(a.MimeType, "word") ||
		strings.Contains(a.MimeType, "excel") ||
		strings.Contains(a.MimeType, "spreadsheet")
}

// Extension returns the file extension
func (a *Attachment) Extension() string {
	return filepath.Ext(a.FileName)
}
