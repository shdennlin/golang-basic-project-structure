package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/shdennlin/golang-basic-project-structure/internal/application/service"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
)

const (
	maxUploadSize = 10 * 1024 * 1024 // 10MB
)

// AttachmentHandler handles attachment-related requests
type AttachmentHandler struct {
	attachmentService *service.AttachmentService
	logger            *zerolog.Logger
}

// NewAttachmentHandler creates a new AttachmentHandler
func NewAttachmentHandler(attachmentService *service.AttachmentService, logger *zerolog.Logger) *AttachmentHandler {
	return &AttachmentHandler{
		attachmentService: attachmentService,
		logger:            logger,
	}
}

// AttachmentDTO represents attachment data in responses
type AttachmentDTO struct {
	ID         string    `json:"id"`
	TaskID     string    `json:"task_id"`
	FileName   string    `json:"file_name"`
	FileSize   int64     `json:"file_size"`
	MimeType   string    `json:"mime_type"`
	UploadedBy string    `json:"uploaded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

// AttachmentListResponse represents the attachment list response
type AttachmentListResponse struct {
	Attachments []AttachmentDTO `json:"attachments"`
	Total       int             `json:"total"`
}

// UploadAttachment handles file upload for a task
// POST /api/v1/tasks/:taskId/attachments
func (h *AttachmentHandler) UploadAttachment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	taskID := chi.URLParam(r, "taskId")

	// Parse task ID
	taskUUID, err := uuid.Parse(taskID)
	if err != nil {
		h.logger.Error().Err(err).Str("task_id", taskID).Msg("Invalid task ID format")
		h.writeError(w, errors.NewValidationError("invalid task ID format"))
		return
	}

	// Get user ID from context
	userID, err := h.getUserIDFromContext(r)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user ID from context")
		h.writeError(w, errors.NewAuthError("unauthorized"))
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		h.logger.Error().Err(err).Msg("Failed to parse multipart form")
		h.writeError(w, errors.NewValidationError("file too large or invalid form data"))
		return
	}

	// Get file from form
	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to read file from form")
		h.writeError(w, errors.NewValidationError("file is required"))
		return
	}
	defer file.Close()

	// Validate file size
	if fileHeader.Size > maxUploadSize {
		h.writeError(w, errors.NewValidationError("file size exceeds 10MB limit"))
		return
	}

	// Detect MIME type
	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	// Upload attachment
	attachment, err := h.attachmentService.Upload(ctx, taskUUID, userID, fileHeader.Filename, fileHeader.Size, mimeType, file)
	if err != nil {
		h.logger.Error().
			Err(err).
			Str("task_id", taskID).
			Str("filename", fileHeader.Filename).
			Msg("Failed to upload attachment")
		h.writeError(w, err)
		return
	}

	h.logger.Info().
		Str("attachment_id", attachment.ID.String()).
		Str("task_id", taskID).
		Str("filename", fileHeader.Filename).
		Msg("Attachment uploaded successfully")

	h.writeJSON(w, http.StatusCreated, h.attachmentToDTO(attachment))
}

// ListAttachments retrieves all attachments for a task
// GET /api/v1/tasks/:taskId/attachments
func (h *AttachmentHandler) ListAttachments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	taskID := chi.URLParam(r, "taskId")

	taskUUID, err := uuid.Parse(taskID)
	if err != nil {
		h.logger.Error().Err(err).Str("task_id", taskID).Msg("Invalid task ID format")
		h.writeError(w, errors.NewValidationError("invalid task ID format"))
		return
	}

	// Get user ID from context
	userID, err := h.getUserIDFromContext(r)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user ID from context")
		h.writeError(w, errors.NewAuthError("unauthorized"))
		return
	}

	attachments, err := h.attachmentService.ListByTask(ctx, taskUUID, userID)
	if err != nil {
		h.logger.Error().Err(err).Str("task_id", taskID).Msg("Failed to list attachments")
		h.writeError(w, err)
		return
	}

	attachmentDTOs := make([]AttachmentDTO, len(attachments))
	for i, attachment := range attachments {
		attachmentDTOs[i] = h.attachmentToDTO(attachment)
	}

	h.writeJSON(w, http.StatusOK, AttachmentListResponse{
		Attachments: attachmentDTOs,
		Total:       len(attachmentDTOs),
	})
}

// GetAttachment retrieves attachment metadata
// GET /api/v1/attachments/:id
func (h *AttachmentHandler) GetAttachment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	attachmentID := chi.URLParam(r, "id")

	id, err := uuid.Parse(attachmentID)
	if err != nil {
		h.logger.Error().Err(err).Str("attachment_id", attachmentID).Msg("Invalid attachment ID format")
		h.writeError(w, errors.NewValidationError("invalid attachment ID format"))
		return
	}

	// Get user ID from context
	userID, err := h.getUserIDFromContext(r)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user ID from context")
		h.writeError(w, errors.NewAuthError("unauthorized"))
		return
	}

	attachment, err := h.attachmentService.GetByID(ctx, id, userID)
	if err != nil {
		h.logger.Error().Err(err).Str("attachment_id", attachmentID).Msg("Failed to find attachment")
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, h.attachmentToDTO(attachment))
}

// DownloadAttachment downloads an attachment file
// GET /api/v1/attachments/:id/download
func (h *AttachmentHandler) DownloadAttachment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	attachmentID := chi.URLParam(r, "id")

	id, err := uuid.Parse(attachmentID)
	if err != nil {
		h.logger.Error().Err(err).Str("attachment_id", attachmentID).Msg("Invalid attachment ID format")
		h.writeError(w, errors.NewValidationError("invalid attachment ID format"))
		return
	}

	// Get user ID from context
	userID, err := h.getUserIDFromContext(r)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user ID from context")
		h.writeError(w, errors.NewAuthError("unauthorized"))
		return
	}

	// Get attachment metadata
	attachment, err2 := h.attachmentService.GetByID(ctx, id, userID)
	if err2 != nil {
		h.logger.Error().Err(err2).Str("attachment_id", attachmentID).Msg("Failed to find attachment")
		h.writeError(w, err2)
		return
	}

	// Download file from storage (returns reader and attachment metadata)
	fileReader, attachment, err2 := h.attachmentService.Download(ctx, id, userID)
	if err2 != nil {
		h.logger.Error().Err(err2).Str("attachment_id", attachmentID).Msg("Failed to download attachment")
		h.writeError(w, err2)
		return
	}
	defer fileReader.Close()

	// Set headers for file download
	w.Header().Set("Content-Type", attachment.MimeType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+attachment.FileName+"\"")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", attachment.FileSize))

	// Stream file to response
	if _, err := io.Copy(w, fileReader); err != nil {
		h.logger.Error().
			Err(err).
			Str("attachment_id", attachmentID).
			Msg("Failed to stream file to response")
		return
	}

	h.logger.Info().
		Str("attachment_id", attachmentID).
		Str("filename", attachment.FileName).
		Msg("Attachment downloaded successfully")
}

// DeleteAttachment deletes an attachment
// DELETE /api/v1/attachments/:id
func (h *AttachmentHandler) DeleteAttachment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	attachmentID := chi.URLParam(r, "id")

	id, err := uuid.Parse(attachmentID)
	if err != nil {
		h.logger.Error().Err(err).Str("attachment_id", attachmentID).Msg("Invalid attachment ID format")
		h.writeError(w, errors.NewValidationError("invalid attachment ID format"))
		return
	}

	// Get user ID from context
	userID, err := h.getUserIDFromContext(r)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user ID from context")
		h.writeError(w, errors.NewAuthError("unauthorized"))
		return
	}

	if err := h.attachmentService.Delete(ctx, id, userID); err != nil {
		h.logger.Error().Err(err).Str("attachment_id", attachmentID).Msg("Failed to delete attachment")
		h.writeError(w, err)
		return
	}

	h.logger.Info().
		Str("attachment_id", attachmentID).
		Msg("Attachment deleted successfully")

	w.WriteHeader(http.StatusNoContent)
}

// getUserIDFromContext extracts the user ID from the request context
func (h *AttachmentHandler) getUserIDFromContext(r *http.Request) (uuid.UUID, error) {
	userIDStr := r.Context().Value("user_id")
	if userIDStr == nil {
		return uuid.Nil, errors.NewAuthError("user ID not found in context")
	}

	return uuid.Parse(userIDStr.(string))
}

// attachmentToDTO converts an Attachment model to AttachmentDTO
func (h *AttachmentHandler) attachmentToDTO(attachment *model.Attachment) AttachmentDTO {
	return AttachmentDTO{
		ID:         attachment.ID.String(),
		TaskID:     attachment.TaskID.String(),
		FileName:   attachment.FileName,
		FileSize:   attachment.FileSize,
		MimeType:   attachment.MimeType,
		UploadedBy: attachment.UploadedBy.String(),
		CreatedAt:  attachment.CreatedAt,
	}
}

// writeJSON writes a JSON response
func (h *AttachmentHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes an error response
func (h *AttachmentHandler) writeError(w http.ResponseWriter, err error) {
	var statusCode int
	var message string

	// Use the error helpers from pkg/errors
	if errors.IsValidation(err) {
		statusCode = http.StatusBadRequest
		message = err.Error()
	} else if errors.IsAuth(err) {
		statusCode = http.StatusUnauthorized
		message = err.Error()
	} else if errors.IsNotFound(err) {
		statusCode = http.StatusNotFound
		message = err.Error()
	} else if errors.IsInternal(err) {
		statusCode = http.StatusInternalServerError
		message = "internal server error"
	} else {
		statusCode = http.StatusInternalServerError
		message = "internal server error"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
