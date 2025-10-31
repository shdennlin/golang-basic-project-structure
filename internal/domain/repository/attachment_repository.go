package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
)

// AttachmentRepository defines the interface for attachment metadata operations.
// Note: This manages metadata only. Actual file storage is handled by FileStorage interface.
// Implementations can use PostgreSQL, MongoDB, or other storage backends.
type AttachmentRepository interface {
	// Create stores attachment metadata after the file has been uploaded to storage.
	// The attachment's StorageKey must be unique across all attachments.
	// Returns error if task doesn't exist or validation fails.
	Create(ctx context.Context, attachment *model.Attachment) error

	// FindByID retrieves attachment metadata by unique identifier.
	// Returns ErrAttachmentNotFound if attachment doesn't exist.
	FindByID(ctx context.Context, id uuid.UUID) (*model.Attachment, error)

	// ListByTask retrieves all attachments associated with a specific task.
	// Returns empty slice if task has no attachments.
	// Ordered by CreatedAt ascending (oldest first).
	ListByTask(ctx context.Context, taskID uuid.UUID) ([]*model.Attachment, error)

	// Delete removes attachment metadata from repository.
	// Note: Caller is responsible for deleting the actual file from FileStorage.
	// Returns ErrAttachmentNotFound if attachment doesn't exist.
	Delete(ctx context.Context, id uuid.UUID) error
}
