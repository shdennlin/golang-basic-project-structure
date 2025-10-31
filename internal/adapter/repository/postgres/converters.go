package postgres

import (
	"fmt"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	valueobject "github.com/shdennlin/golang-basic-project-structure/internal/domain/value_object"
)

// User Converters

// ToUserModel converts a domain User to a GORM UserModel
func ToUserModel(user *model.User) (*UserModel, error) {
	if user == nil {
		return nil, fmt.Errorf("user cannot be nil")
	}

	return &UserModel{
		ID:           user.ID,
		Email:        user.Email.String(),
		Name:         user.Name,
		PasswordHash: user.Password.Hash(),
		IsActive:     user.IsActive,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		LastLoginAt:  user.LastLoginAt,
	}, nil
}

// ToUserDomain converts a GORM UserModel to a domain User
func ToUserDomain(userModel *UserModel) (*model.User, error) {
	if userModel == nil {
		return nil, fmt.Errorf("user model cannot be nil")
	}

	email, err := valueobject.NewEmail(userModel.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email in database: %w", err)
	}

	password := valueobject.NewPasswordFromHash(userModel.PasswordHash)

	return &model.User{
		ID:          userModel.ID,
		Email:       email,
		Name:        userModel.Name,
		Password:    password,
		IsActive:    userModel.IsActive,
		CreatedAt:   userModel.CreatedAt,
		UpdatedAt:   userModel.UpdatedAt,
		LastLoginAt: userModel.LastLoginAt,
	}, nil
}

// Task Converters

// ToTaskModel converts a domain Task to a GORM TaskModel
func ToTaskModel(task *model.Task) (*TaskModel, error) {
	if task == nil {
		return nil, fmt.Errorf("task cannot be nil")
	}

	return &TaskModel{
		ID:          task.ID,
		UserID:      task.UserID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		Priority:    string(task.Priority),
		DueDate:     task.DueDate,
		CompletedAt: task.CompletedAt,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}, nil
}

// ToTaskDomain converts a GORM TaskModel to a domain Task
func ToTaskDomain(taskModel *TaskModel) (*model.Task, error) {
	if taskModel == nil {
		return nil, fmt.Errorf("task model cannot be nil")
	}

	status := model.TaskStatus(taskModel.Status)
	if !status.IsValid() {
		return nil, fmt.Errorf("invalid task status in database: %s", taskModel.Status)
	}

	priority := model.TaskPriority(taskModel.Priority)
	if !priority.IsValid() {
		return nil, fmt.Errorf("invalid task priority in database: %s", taskModel.Priority)
	}

	return &model.Task{
		ID:          taskModel.ID,
		UserID:      taskModel.UserID,
		Title:       taskModel.Title,
		Description: taskModel.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     taskModel.DueDate,
		CompletedAt: taskModel.CompletedAt,
		CreatedAt:   taskModel.CreatedAt,
		UpdatedAt:   taskModel.UpdatedAt,
	}, nil
}

// Attachment Converters

// ToAttachmentModel converts a domain Attachment to a GORM AttachmentModel
func ToAttachmentModel(attachment *model.Attachment) (*AttachmentModel, error) {
	if attachment == nil {
		return nil, fmt.Errorf("attachment cannot be nil")
	}

	return &AttachmentModel{
		ID:         attachment.ID,
		TaskID:     attachment.TaskID,
		FileName:   attachment.FileName,
		FileSize:   attachment.FileSize,
		MimeType:   attachment.MimeType,
		StorageKey: attachment.StorageKey,
		UploadedBy: attachment.UploadedBy,
		CreatedAt:  attachment.CreatedAt,
	}, nil
}

// ToAttachmentDomain converts a GORM AttachmentModel to a domain Attachment
func ToAttachmentDomain(attachmentModel *AttachmentModel) (*model.Attachment, error) {
	if attachmentModel == nil {
		return nil, fmt.Errorf("attachment model cannot be nil")
	}

	return &model.Attachment{
		ID:         attachmentModel.ID,
		TaskID:     attachmentModel.TaskID,
		FileName:   attachmentModel.FileName,
		FileSize:   attachmentModel.FileSize,
		MimeType:   attachmentModel.MimeType,
		StorageKey: attachmentModel.StorageKey,
		UploadedBy: attachmentModel.UploadedBy,
		CreatedAt:  attachmentModel.CreatedAt,
	}, nil
}
