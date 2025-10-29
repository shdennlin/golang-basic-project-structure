package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Task represents a task entity
type Task struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Title       string
	Description string
	Status      TaskStatus
	Priority    TaskPriority
	DueDate     *time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewTask creates a new Task
func NewTask(userID uuid.UUID, title, description string, priority TaskPriority) (*Task, error) {
	// Validate title
	if len(title) < 1 || len(title) > 200 {
		return nil, ErrInvalidTitle
	}

	// Validate description length
	if len(description) > 5000 {
		return nil, ErrInvalidDescription
	}

	// Validate priority
	if !priority.IsValid() {
		return nil, ErrInvalidPriority
	}

	now := time.Now()
	return &Task{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       title,
		Description: description,
		Status:      TaskStatusPending,
		Priority:    priority,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// Start transitions the task to in-progress status
func (t *Task) Start() error {
	if t.Status != TaskStatusPending {
		return fmt.Errorf("cannot start task: current status is %s", t.Status)
	}
	t.Status = TaskStatusInProgress
	t.UpdatedAt = time.Now()
	return nil
}

// Complete transitions the task to completed status
func (t *Task) Complete() error {
	if t.Status == TaskStatusCompleted {
		return ErrTaskAlreadyCompleted
	}
	if t.Status == TaskStatusCancelled {
		return ErrTaskCancelled
	}
	
	now := time.Now()
	t.Status = TaskStatusCompleted
	t.CompletedAt = &now
	t.UpdatedAt = now
	return nil
}

// Cancel transitions the task to cancelled status
func (t *Task) Cancel() error {
	if t.Status == TaskStatusCompleted {
		return ErrTaskAlreadyCompleted
	}
	if t.Status == TaskStatusCancelled {
		return ErrTaskCancelled
	}
	
	t.Status = TaskStatusCancelled
	t.UpdatedAt = time.Now()
	return nil
}

// UpdateTitle updates the task title
func (t *Task) UpdateTitle(title string) error {
	if t.Status == TaskStatusCompleted || t.Status == TaskStatusCancelled {
		return ErrTaskImmutable
	}
	if len(title) < 1 || len(title) > 200 {
		return ErrInvalidTitle
	}
	t.Title = title
	t.UpdatedAt = time.Now()
	return nil
}

// UpdateDescription updates the task description
func (t *Task) UpdateDescription(description string) error {
	if t.Status == TaskStatusCompleted || t.Status == TaskStatusCancelled {
		return ErrTaskImmutable
	}
	if len(description) > 5000 {
		return ErrInvalidDescription
	}
	t.Description = description
	t.UpdatedAt = time.Now()
	return nil
}

// UpdatePriority updates the task priority
func (t *Task) UpdatePriority(priority TaskPriority) error {
	if t.Status == TaskStatusCompleted || t.Status == TaskStatusCancelled {
		return ErrTaskImmutable
	}
	if !priority.IsValid() {
		return ErrInvalidPriority
	}
	t.Priority = priority
	t.UpdatedAt = time.Now()
	return nil
}

// SetDueDate sets the task due date
func (t *Task) SetDueDate(dueDate time.Time) error {
	if t.Status == TaskStatusCompleted || t.Status == TaskStatusCancelled {
		return ErrTaskImmutable
	}
	t.DueDate = &dueDate
	t.UpdatedAt = time.Now()
	return nil
}

// IsOverdue checks if the task is overdue
func (t *Task) IsOverdue() bool {
	if t.Status == TaskStatusCompleted || t.Status == TaskStatusCancelled {
		return false
	}
	if t.DueDate == nil {
		return false
	}
	return t.DueDate.Before(time.Now())
}

// CanBeModified checks if the task can be modified
func (t *Task) CanBeModified() bool {
	return t.Status != TaskStatusCompleted && t.Status != TaskStatusCancelled
}
