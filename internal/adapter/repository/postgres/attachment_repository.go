package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
)

// PostgresAttachmentRepository implements repository.AttachmentRepository using PostgreSQL with GORM
type PostgresAttachmentRepository struct {
	db *gorm.DB
}

// NewPostgresAttachmentRepository creates a new PostgreSQL attachment repository
func NewPostgresAttachmentRepository(db *gorm.DB) repository.AttachmentRepository {
	return &PostgresAttachmentRepository{db: db}
}

// Create stores attachment metadata after the file has been uploaded to storage
func (r *PostgresAttachmentRepository) Create(ctx context.Context, attachment *model.Attachment) error {
	attachmentModel, err := ToAttachmentModel(attachment)
	if err != nil {
		return fmt.Errorf("failed to convert attachment to model: %w", err)
	}

	if err := r.db.WithContext(ctx).Create(attachmentModel).Error; err != nil {
		return mapAttachmentError(err)
	}

	return nil
}

// FindByID retrieves attachment metadata by unique identifier
func (r *PostgresAttachmentRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Attachment, error) {
	var attachmentModel AttachmentModel

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&attachmentModel).Error

	if err != nil {
		return nil, mapAttachmentError(err)
	}

	return ToAttachmentDomain(&attachmentModel)
}

// ListByTask retrieves all attachments associated with a specific task
func (r *PostgresAttachmentRepository) ListByTask(ctx context.Context, taskID uuid.UUID) ([]*model.Attachment, error) {
	var attachmentModels []AttachmentModel

	err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("created_at ASC").
		Find(&attachmentModels).Error

	if err != nil {
		return nil, mapAttachmentError(err)
	}

	// Convert to domain models
	attachments := make([]*model.Attachment, 0, len(attachmentModels))
	for _, attachmentModel := range attachmentModels {
		attachment, err := ToAttachmentDomain(&attachmentModel)
		if err != nil {
			return nil, fmt.Errorf("failed to convert attachment model: %w", err)
		}
		attachments = append(attachments, attachment)
	}

	return attachments, nil
}

// Delete removes attachment metadata from repository
// Note: Caller is responsible for deleting the actual file from FileStorage
func (r *PostgresAttachmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&AttachmentModel{})

	if result.Error != nil {
		return mapAttachmentError(result.Error)
	}

	if result.RowsAffected == 0 {
		return model.ErrAttachmentNotFound
	}

	return nil
}

// mapAttachmentError maps GORM errors to domain errors
func mapAttachmentError(err error) error {
	if err == nil {
		return nil
	}

	// Record not found
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrAttachmentNotFound
	}

	// Duplicate key (unique storage_key constraint)
	if errors.Is(err, gorm.ErrDuplicatedKey) ||
	   strings.Contains(err.Error(), "duplicate key") ||
	   strings.Contains(err.Error(), "idx_attachments_storage_key") {
		return fmt.Errorf("storage key already exists: %w", err)
	}

	// Foreign key violation (invalid task_id or uploaded_by)
	if strings.Contains(err.Error(), "foreign key constraint") ||
	   strings.Contains(err.Error(), "violates foreign key") {
		return fmt.Errorf("invalid task_id or uploaded_by: %w", err)
	}

	// Generic database error
	return fmt.Errorf("database error: %w", err)
}
