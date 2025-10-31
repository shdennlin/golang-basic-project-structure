package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
)

// TaskFilter defines filtering and pagination options for task queries.
type TaskFilter struct {
	// Status filters tasks by their current status (nil = no filter)
	Status *model.TaskStatus

	// Priority filters tasks by priority level (nil = no filter)
	Priority *model.TaskPriority

	// DueBefore filters tasks due before this timestamp (nil = no filter)
	DueBefore *time.Time

	// DueAfter filters tasks due after this timestamp (nil = no filter)
	DueAfter *time.Time

	// Offset is the number of records to skip (for pagination)
	Offset int

	// Limit is the maximum number of records to return
	Limit int
}

// TaskRepository defines the interface for task data access operations.
// Implementations can use PostgreSQL, MongoDB, or other storage backends.
type TaskRepository interface {
	// Create creates a new task in the repository.
	// Returns error if validation fails or user doesn't exist.
	Create(ctx context.Context, task *model.Task) error

	// FindByID retrieves a task by its unique identifier.
	// Returns ErrTaskNotFound if task doesn't exist.
	FindByID(ctx context.Context, id uuid.UUID) (*model.Task, error)

	// ListByUser retrieves tasks for a specific user with optional filtering.
	// Returns slice of tasks, total count matching filter, and error.
	// Filter can specify status, priority, due date ranges, and pagination.
	ListByUser(ctx context.Context, userID uuid.UUID, filter TaskFilter) ([]*model.Task, int64, error)

	// Update updates an existing task's information.
	// Enforces immutability rules (completed/cancelled tasks cannot be modified).
	// Returns ErrTaskNotFound if task doesn't exist.
	// Returns ErrTaskImmutable if attempting to modify completed/cancelled task.
	Update(ctx context.Context, task *model.Task) error

	// Delete performs a hard delete of the task.
	// Cascades to delete all associated attachments.
	// Returns ErrTaskNotFound if task doesn't exist.
	Delete(ctx context.Context, id uuid.UUID) error

	// FindOverdue retrieves all tasks that are past their due date
	// and not in COMPLETED or CANCELLED status.
	FindOverdue(ctx context.Context) ([]*model.Task, error)
}
