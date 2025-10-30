package model

import "errors"

// Domain errors
var (
	// User errors
	ErrInvalidEmail    = errors.New("invalid email format")
	ErrInvalidName     = errors.New("name must be between 2 and 100 characters")
	ErrInvalidPassword = errors.New("invalid password")
	ErrUserNotFound    = errors.New("user not found")
	ErrUserInactive    = errors.New("user is inactive")
	ErrDuplicateEmail  = errors.New("email already exists")

	// Task errors
	ErrInvalidTitle         = errors.New("title must be between 1 and 200 characters")
	ErrInvalidDescription   = errors.New("description cannot exceed 5000 characters")
	ErrInvalidPriority      = errors.New("invalid task priority")
	ErrInvalidStatus        = errors.New("invalid task status")
	ErrTaskNotFound         = errors.New("task not found")
	ErrTaskAlreadyCompleted = errors.New("task is already completed")
	ErrTaskCancelled        = errors.New("task is cancelled")
	ErrTaskImmutable        = errors.New("completed or cancelled tasks cannot be modified")
	ErrUnauthorizedAccess   = errors.New("unauthorized to access this task")

	// Attachment errors
	ErrInvalidFileName    = errors.New("file name must be between 1 and 255 characters")
	ErrInvalidFileSize    = errors.New("file size must be between 1 byte and 10MB")
	ErrInvalidMimeType    = errors.New("file type not allowed")
	ErrAttachmentNotFound = errors.New("attachment not found")
	ErrTooManyAttachments = errors.New("too many attachments for this task")

	// General errors
	ErrNotFound      = errors.New("resource not found")
	ErrAlreadyExists = errors.New("resource already exists")
)
