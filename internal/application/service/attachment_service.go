package service

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
)

// AttachmentService provides business logic for file attachments
type AttachmentService struct {
	attachmentRepo repository.AttachmentRepository
	taskRepo       repository.TaskRepository
	fileStorage    repository.FileStorage
}

// NewAttachmentService creates a new AttachmentService instance
func NewAttachmentService(
	attachmentRepo repository.AttachmentRepository,
	taskRepo repository.TaskRepository,
	fileStorage repository.FileStorage,
) *AttachmentService {
	return &AttachmentService{
		attachmentRepo: attachmentRepo,
		taskRepo:       taskRepo,
		fileStorage:    fileStorage,
	}
}

// Upload uploads a file and creates attachment metadata
func (s *AttachmentService) Upload(ctx context.Context, taskID, uploadedBy uuid.UUID, fileName string, fileSize int64, mimeType string, data io.Reader) (*model.Attachment, error) {
	// Verify task ownership
	task, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		if err == model.ErrTaskNotFound {
			return nil, errors.NotFoundError("task")
		}
		return nil, errors.InternalError("failed to fetch task", err)
	}

	if task.UserID != uploadedBy {
		return nil, errors.ForbiddenError("not authorized to add attachments to this task")
	}

	// Check attachment limit (max 10 per task)
	existingAttachments, err := s.attachmentRepo.ListByTask(ctx, taskID)
	if err != nil {
		return nil, errors.InternalError("failed to check existing attachments", err)
	}

	if len(existingAttachments) >= 10 {
		return nil, errors.ValidationError("maximum 10 attachments per task")
	}

	// Validate file size (max 10MB)
	maxFileSize := int64(10 * 1024 * 1024) // 10MB
	if fileSize <= 0 || fileSize > maxFileSize {
		return nil, errors.ValidationError(fmt.Sprintf("file size must be between 1 byte and %d bytes (10MB)", maxFileSize))
	}

	// Create attachment entity (validates file type)
	attachment, err := model.NewAttachment(taskID, uploadedBy, fileName, fileSize, mimeType)
	if err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	// Generate unique storage key
	storageKey := generateStorageKey(taskID, attachment.ID, fileName)
	attachment.StorageKey = storageKey

	// Upload file to storage
	if err := s.fileStorage.Upload(ctx, storageKey, data, mimeType); err != nil {
		return nil, errors.InternalError("failed to upload file to storage", err)
	}

	// Save attachment metadata
	// Note: If this fails, we have an orphaned file in storage
	// In production, implement a cleanup job or use two-phase commit
	if err := s.attachmentRepo.Create(ctx, attachment); err != nil {
		// Attempt to clean up the uploaded file
		_ = s.fileStorage.Delete(ctx, storageKey)
		return nil, errors.InternalError("failed to save attachment metadata", err)
	}

	return attachment, nil
}

// GenerateUploadURL generates a presigned URL for direct client upload
func (s *AttachmentService) GenerateUploadURL(ctx context.Context, taskID, uploadedBy uuid.UUID, fileName, mimeType string) (string, string, error) {
	// Verify task ownership
	task, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		if err == model.ErrTaskNotFound {
			return "", "", errors.NotFoundError("task")
		}
		return "", "", errors.InternalError("failed to fetch task", err)
	}

	if task.UserID != uploadedBy {
		return "", "", errors.ForbiddenError("not authorized to add attachments to this task")
	}

	// Check attachment limit
	existingAttachments, err := s.attachmentRepo.ListByTask(ctx, taskID)
	if err != nil {
		return "", "", errors.InternalError("failed to check existing attachments", err)
	}

	if len(existingAttachments) >= 10 {
		return "", "", errors.ValidationError("maximum 10 attachments per task")
	}

	// Generate unique attachment ID and storage key
	attachmentID := uuid.New()
	storageKey := generateStorageKey(taskID, attachmentID, fileName)

	// Generate presigned upload URL (15 minutes expiry)
	uploadURL, err := s.fileStorage.GenerateUploadURL(ctx, storageKey, mimeType, 15*time.Minute)
	if err != nil {
		return "", "", errors.InternalError("failed to generate upload URL", err)
	}

	return uploadURL, storageKey, nil
}

// Download retrieves a file with ownership verification
func (s *AttachmentService) Download(ctx context.Context, attachmentID, requestingUserID uuid.UUID) (io.ReadCloser, *model.Attachment, error) {
	// Get attachment metadata
	attachment, err := s.attachmentRepo.FindByID(ctx, attachmentID)
	if err != nil {
		if err == model.ErrAttachmentNotFound {
			return nil, nil, errors.NotFoundError("attachment")
		}
		return nil, nil, errors.InternalError("failed to fetch attachment", err)
	}

	// Verify task ownership
	if err := s.verifyTaskOwnership(ctx, attachment.TaskID, requestingUserID); err != nil {
		return nil, nil, err
	}

	// Download file from storage
	fileReader, err := s.fileStorage.Download(ctx, attachment.StorageKey)
	if err != nil {
		return nil, nil, errors.InternalError("failed to download file from storage", err)
	}

	return fileReader, attachment, nil
}

// GenerateDownloadURL generates a presigned URL for direct client download
func (s *AttachmentService) GenerateDownloadURL(ctx context.Context, attachmentID, requestingUserID uuid.UUID) (string, error) {
	// Get attachment metadata
	attachment, err := s.attachmentRepo.FindByID(ctx, attachmentID)
	if err != nil {
		if err == model.ErrAttachmentNotFound {
			return "", errors.NotFoundError("attachment")
		}
		return "", errors.InternalError("failed to fetch attachment", err)
	}

	// Verify task ownership
	if err := s.verifyTaskOwnership(ctx, attachment.TaskID, requestingUserID); err != nil {
		return "", err
	}

	// Generate presigned download URL (1 hour expiry)
	downloadURL, err := s.fileStorage.GenerateDownloadURL(ctx, attachment.StorageKey, 1*time.Hour)
	if err != nil {
		return "", errors.InternalError("failed to generate download URL", err)
	}

	return downloadURL, nil
}

// GetByID retrieves attachment metadata with ownership verification
func (s *AttachmentService) GetByID(ctx context.Context, attachmentID, requestingUserID uuid.UUID) (*model.Attachment, error) {
	// Get attachment metadata
	attachment, err := s.attachmentRepo.FindByID(ctx, attachmentID)
	if err != nil {
		if err == model.ErrAttachmentNotFound {
			return nil, errors.NotFoundError("attachment")
		}
		return nil, errors.InternalError("failed to fetch attachment", err)
	}

	// Verify task ownership
	if err := s.verifyTaskOwnership(ctx, attachment.TaskID, requestingUserID); err != nil {
		return nil, err
	}

	return attachment, nil
}

// ListByTask retrieves all attachments for a task with ownership verification
func (s *AttachmentService) ListByTask(ctx context.Context, taskID, requestingUserID uuid.UUID) ([]*model.Attachment, error) {
	// Verify task ownership
	if err := s.verifyTaskOwnership(ctx, taskID, requestingUserID); err != nil {
		return nil, err
	}

	// Get attachments
	attachments, err := s.attachmentRepo.ListByTask(ctx, taskID)
	if err != nil {
		return nil, errors.InternalError("failed to fetch attachments", err)
	}

	return attachments, nil
}

// Delete removes an attachment (metadata and file) with authorization
func (s *AttachmentService) Delete(ctx context.Context, attachmentID, requestingUserID uuid.UUID) error {
	// Get attachment metadata
	attachment, err := s.attachmentRepo.FindByID(ctx, attachmentID)
	if err != nil {
		if err == model.ErrAttachmentNotFound {
			return errors.NotFoundError("attachment")
		}
		return errors.InternalError("failed to fetch attachment", err)
	}

	// Verify authorization (either uploader or task owner)
	task, err := s.taskRepo.FindByID(ctx, attachment.TaskID)
	if err != nil {
		if err == model.ErrTaskNotFound {
			return errors.NotFoundError("task")
		}
		return errors.InternalError("failed to fetch task", err)
	}

	if attachment.UploadedBy != requestingUserID && task.UserID != requestingUserID {
		return errors.ForbiddenError("not authorized to delete this attachment")
	}

	// Delete from storage first
	if err := s.fileStorage.Delete(ctx, attachment.StorageKey); err != nil {
		// Log error but continue with metadata deletion
		// File might already be deleted or storage might be temporarily unavailable
	}

	// Delete metadata
	if err := s.attachmentRepo.Delete(ctx, attachmentID); err != nil {
		if err == model.ErrAttachmentNotFound {
			return errors.NotFoundError("attachment")
		}
		return errors.InternalError("failed to delete attachment metadata", err)
	}

	return nil
}

// verifyTaskOwnership checks if the requesting user owns the task
func (s *AttachmentService) verifyTaskOwnership(ctx context.Context, taskID, userID uuid.UUID) error {
	task, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		if err == model.ErrTaskNotFound {
			return errors.NotFoundError("task")
		}
		return errors.InternalError("failed to fetch task", err)
	}

	if task.UserID != userID {
		return errors.ForbiddenError("not authorized to access this task's attachments")
	}

	return nil
}

// generateStorageKey creates a unique storage key for a file
// Pattern: tasks/{taskID}/attachments/{attachmentID}{extension}
func generateStorageKey(taskID, attachmentID uuid.UUID, fileName string) string {
	ext := filepath.Ext(fileName)
	return fmt.Sprintf("tasks/%s/attachments/%s%s", taskID.String(), attachmentID.String(), ext)
}
