package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
)

// PostgresTaskRepository implements repository.TaskRepository using PostgreSQL with GORM
type PostgresTaskRepository struct {
	db *gorm.DB
}

// NewPostgresTaskRepository creates a new PostgreSQL task repository
func NewPostgresTaskRepository(db *gorm.DB) repository.TaskRepository {
	return &PostgresTaskRepository{db: db}
}

// Create creates a new task in the database
func (r *PostgresTaskRepository) Create(ctx context.Context, task *model.Task) error {
	taskModel, err := ToTaskModel(task)
	if err != nil {
		return fmt.Errorf("failed to convert task to model: %w", err)
	}

	if err := r.db.WithContext(ctx).Create(taskModel).Error; err != nil {
		return mapTaskError(err)
	}

	return nil
}

// FindByID retrieves a task by its unique identifier
func (r *PostgresTaskRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	var taskModel TaskModel

	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&taskModel).Error

	if err != nil {
		return nil, mapTaskError(err)
	}

	return ToTaskDomain(&taskModel)
}

// ListByUser retrieves tasks for a specific user with optional filtering
func (r *PostgresTaskRepository) ListByUser(ctx context.Context, userID uuid.UUID, filter repository.TaskFilter) ([]*model.Task, int64, error) {
	// Build base query
	query := r.db.WithContext(ctx).Model(&TaskModel{}).Where("user_id = ?", userID)

	// Apply filters
	query = applyTaskFilter(query, filter)

	// Count total matching tasks
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, mapTaskError(err)
	}

	// Apply pagination and ordering
	var taskModels []TaskModel
	err := query.
		Order("created_at DESC").
		Offset(filter.Offset).
		Limit(filter.Limit).
		Find(&taskModels).Error

	if err != nil {
		return nil, 0, mapTaskError(err)
	}

	// Convert to domain models
	tasks := make([]*model.Task, 0, len(taskModels))
	for _, taskModel := range taskModels {
		task, err := ToTaskDomain(&taskModel)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to convert task model: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, total, nil
}

// Update updates an existing task's information
func (r *PostgresTaskRepository) Update(ctx context.Context, task *model.Task) error {
	// Check immutability rules
	if !task.CanBeModified() {
		return model.ErrTaskImmutable
	}

	taskModel, err := ToTaskModel(task)
	if err != nil {
		return fmt.Errorf("failed to convert task to model: %w", err)
	}

	// Update all fields except ID, UserID, and CreatedAt
	result := r.db.WithContext(ctx).
		Model(&TaskModel{}).
		Where("id = ?", task.ID).
		Updates(map[string]interface{}{
			"title":        taskModel.Title,
			"description":  taskModel.Description,
			"status":       taskModel.Status,
			"priority":     taskModel.Priority,
			"due_date":     taskModel.DueDate,
			"completed_at": taskModel.CompletedAt,
			"updated_at":   taskModel.UpdatedAt,
		})

	if result.Error != nil {
		return mapTaskError(result.Error)
	}

	if result.RowsAffected == 0 {
		return model.ErrTaskNotFound
	}

	return nil
}

// Delete performs a hard delete of the task (cascades to attachments)
func (r *PostgresTaskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&TaskModel{})

	if result.Error != nil {
		return mapTaskError(result.Error)
	}

	if result.RowsAffected == 0 {
		return model.ErrTaskNotFound
	}

	return nil
}

// FindOverdue retrieves all tasks that are past their due date and not completed/cancelled
func (r *PostgresTaskRepository) FindOverdue(ctx context.Context) ([]*model.Task, error) {
	var taskModels []TaskModel

	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("due_date < ?", now).
		Where("status NOT IN ?", []string{
			string(model.TaskStatusCompleted),
			string(model.TaskStatusCancelled),
		}).
		Order("due_date ASC").
		Find(&taskModels).Error

	if err != nil {
		return nil, mapTaskError(err)
	}

	// Convert to domain models
	tasks := make([]*model.Task, 0, len(taskModels))
	for _, taskModel := range taskModels {
		task, err := ToTaskDomain(&taskModel)
		if err != nil {
			return nil, fmt.Errorf("failed to convert task model: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

// applyTaskFilter applies TaskFilter conditions to a GORM query
func applyTaskFilter(query *gorm.DB, filter repository.TaskFilter) *gorm.DB {
	// Status filter
	if filter.Status != nil {
		query = query.Where("status = ?", string(*filter.Status))
	}

	// Priority filter
	if filter.Priority != nil {
		query = query.Where("priority = ?", string(*filter.Priority))
	}

	// Due date range filters
	if filter.DueBefore != nil {
		query = query.Where("due_date < ?", *filter.DueBefore)
	}

	if filter.DueAfter != nil {
		query = query.Where("due_date > ?", *filter.DueAfter)
	}

	return query
}

// mapTaskError maps GORM errors to domain errors
func mapTaskError(err error) error {
	if err == nil {
		return nil
	}

	// Record not found
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.ErrTaskNotFound
	}

	// Foreign key violation (invalid user_id)
	if strings.Contains(err.Error(), "foreign key constraint") ||
	   strings.Contains(err.Error(), "violates foreign key") {
		return fmt.Errorf("invalid user_id or foreign key constraint: %w", err)
	}

	// Generic database error
	return fmt.Errorf("database error: %w", err)
}
