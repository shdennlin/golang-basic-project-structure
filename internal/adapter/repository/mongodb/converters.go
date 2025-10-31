package mongodb

import (
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	valueobject "github.com/shdennlin/golang-basic-project-structure/internal/domain/value_object"
)

// User Converters

// ToUserDocument converts a domain User to a MongoDB UserDocument
func ToUserDocument(user *model.User) (*UserDocument, error) {
	if user == nil {
		return nil, fmt.Errorf("user cannot be nil")
	}

	return &UserDocument{
		UUID:         user.ID.String(),
		Email:        user.Email.String(),
		Name:         user.Name,
		PasswordHash: user.Password.Hash(),
		IsActive:     user.IsActive,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		LastLoginAt:  user.LastLoginAt,
	}, nil
}

// ToUserDomain converts a MongoDB UserDocument to a domain User
func ToUserDomain(doc *UserDocument) (*model.User, error) {
	if doc == nil {
		return nil, fmt.Errorf("user document cannot be nil")
	}

	// Parse UUID from string
	id, err := uuid.Parse(doc.UUID)
	if err != nil {
		return nil, fmt.Errorf("invalid UUID in database: %w", err)
	}

	// Reconstruct email value object
	email, err := valueobject.NewEmail(doc.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email in database: %w", err)
	}

	// Reconstruct password value object
	password := valueobject.NewPasswordFromHash(doc.PasswordHash)

	return &model.User{
		ID:          id,
		Email:       email,
		Name:        doc.Name,
		Password:    password,
		IsActive:    doc.IsActive,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
		LastLoginAt: doc.LastLoginAt,
	}, nil
}

// Task Converters

// ToTaskDocument converts a domain Task to a MongoDB TaskDocument
func ToTaskDocument(task *model.Task) (*TaskDocument, error) {
	if task == nil {
		return nil, fmt.Errorf("task cannot be nil")
	}

	return &TaskDocument{
		UUID:        task.ID.String(),
		UserID:      task.UserID.String(),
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

// ToTaskDomain converts a MongoDB TaskDocument to a domain Task
func ToTaskDomain(doc *TaskDocument) (*model.Task, error) {
	if doc == nil {
		return nil, fmt.Errorf("task document cannot be nil")
	}

	// Parse UUIDs from strings
	id, err := uuid.Parse(doc.UUID)
	if err != nil {
		return nil, fmt.Errorf("invalid task UUID in database: %w", err)
	}

	userID, err := uuid.Parse(doc.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user UUID in database: %w", err)
	}

	// Validate enums
	status := model.TaskStatus(doc.Status)
	if !status.IsValid() {
		return nil, fmt.Errorf("invalid task status in database: %s", doc.Status)
	}

	priority := model.TaskPriority(doc.Priority)
	if !priority.IsValid() {
		return nil, fmt.Errorf("invalid task priority in database: %s", doc.Priority)
	}

	return &model.Task{
		ID:          id,
		UserID:      userID,
		Title:       doc.Title,
		Description: doc.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     doc.DueDate,
		CompletedAt: doc.CompletedAt,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}, nil
}

// generateObjectID generates a new MongoDB ObjectID or returns existing one
func generateObjectID(id primitive.ObjectID) primitive.ObjectID {
	if id.IsZero() {
		return primitive.NewObjectID()
	}
	return id
}
