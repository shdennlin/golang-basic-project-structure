package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
)

// TaskService provides business logic for task operations
type TaskService struct {
	taskRepo repository.TaskRepository
	userRepo repository.UserRepository
}

// NewTaskService creates a new TaskService instance
func NewTaskService(taskRepo repository.TaskRepository, userRepo repository.UserRepository) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
		userRepo: userRepo,
	}
}

// Create creates a new task for a user
func (s *TaskService) Create(ctx context.Context, userID uuid.UUID, title, description string, priority model.TaskPriority, dueDate *time.Time) (*model.Task, error) {
	// Verify user exists and is active
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if err == model.ErrUserNotFound {
			return nil, errors.NotFoundError("user")
		}
		return nil, errors.InternalError("failed to verify user", err)
	}

	if !user.IsActive {
		return nil, errors.ForbiddenError("user account is deactivated")
	}

	// Create task entity (domain validation happens here)
	task, err := model.NewTask(userID, title, description, priority)
	if err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	// Set due date if provided
	if dueDate != nil {
		if err := task.SetDueDate(*dueDate); err != nil {
			return nil, errors.ValidationError(err.Error())
		}
	}

	// Persist task
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, errors.InternalError("failed to create task", err)
	}

	return task, nil
}

// GetByID retrieves a task by ID with ownership verification
func (s *TaskService) GetByID(ctx context.Context, taskID uuid.UUID, requestingUserID uuid.UUID) (*model.Task, error) {
	task, err := s.verifyOwnership(ctx, taskID, requestingUserID)
	if err != nil {
		return nil, err
	}

	return task, nil
}

// Update updates task fields with ownership verification
func (s *TaskService) Update(ctx context.Context, taskID uuid.UUID, requestingUserID uuid.UUID, title *string, description *string, priority *model.TaskPriority, dueDate *time.Time) (*model.Task, error) {
	// Verify ownership
	task, err := s.verifyOwnership(ctx, taskID, requestingUserID)
	if err != nil {
		return nil, err
	}

	// Check if task can be modified
	if !task.CanBeModified() {
		return nil, errors.ValidationError("cannot modify completed or cancelled tasks")
	}

	// Update fields
	if title != nil {
		if err := task.UpdateTitle(*title); err != nil {
			return nil, errors.ValidationError(err.Error())
		}
	}

	if description != nil {
		if err := task.UpdateDescription(*description); err != nil {
			return nil, errors.ValidationError(err.Error())
		}
	}

	if priority != nil {
		if err := task.UpdatePriority(*priority); err != nil {
			return nil, errors.ValidationError(err.Error())
		}
	}

	if dueDate != nil {
		if err := task.SetDueDate(*dueDate); err != nil {
			return nil, errors.ValidationError(err.Error())
		}
	}

	// Persist changes
	if err := s.taskRepo.Update(ctx, task); err != nil {
		if err == model.ErrTaskNotFound {
			return nil, errors.NotFoundError("task")
		}
		if err == model.ErrTaskImmutable {
			return nil, errors.ValidationError("cannot modify completed or cancelled tasks")
		}
		return nil, errors.InternalError("failed to update task", err)
	}

	return task, nil
}

// StartTask transitions a task to IN_PROGRESS status
func (s *TaskService) StartTask(ctx context.Context, taskID uuid.UUID, requestingUserID uuid.UUID) (*model.Task, error) {
	// Verify ownership
	task, err := s.verifyOwnership(ctx, taskID, requestingUserID)
	if err != nil {
		return nil, err
	}

	// Start task (domain handles state transition validation)
	if err := task.Start(); err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	// Persist changes
	if err := s.taskRepo.Update(ctx, task); err != nil {
		if err == model.ErrTaskNotFound {
			return nil, errors.NotFoundError("task")
		}
		return nil, errors.InternalError("failed to start task", err)
	}

	return task, nil
}

// CompleteTask transitions a task to COMPLETED status
func (s *TaskService) CompleteTask(ctx context.Context, taskID uuid.UUID, requestingUserID uuid.UUID) (*model.Task, error) {
	// Verify ownership
	task, err := s.verifyOwnership(ctx, taskID, requestingUserID)
	if err != nil {
		return nil, err
	}

	// Complete task (domain handles state transition validation)
	if err := task.Complete(); err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	// Persist changes
	if err := s.taskRepo.Update(ctx, task); err != nil {
		if err == model.ErrTaskNotFound {
			return nil, errors.NotFoundError("task")
		}
		return nil, errors.InternalError("failed to complete task", err)
	}

	return task, nil
}

// CancelTask transitions a task to CANCELLED status
func (s *TaskService) CancelTask(ctx context.Context, taskID uuid.UUID, requestingUserID uuid.UUID) (*model.Task, error) {
	// Verify ownership
	task, err := s.verifyOwnership(ctx, taskID, requestingUserID)
	if err != nil {
		return nil, err
	}

	// Cancel task (domain handles state transition validation)
	if err := task.Cancel(); err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	// Persist changes
	if err := s.taskRepo.Update(ctx, task); err != nil {
		if err == model.ErrTaskNotFound {
			return nil, errors.NotFoundError("task")
		}
		return nil, errors.InternalError("failed to cancel task", err)
	}

	return task, nil
}

// Delete deletes a task with ownership verification
func (s *TaskService) Delete(ctx context.Context, taskID uuid.UUID, requestingUserID uuid.UUID) error {
	// Verify ownership
	_, err := s.verifyOwnership(ctx, taskID, requestingUserID)
	if err != nil {
		return err
	}

	// Delete task (hard delete, cascades to attachments)
	if err := s.taskRepo.Delete(ctx, taskID); err != nil {
		if err == model.ErrTaskNotFound {
			return errors.NotFoundError("task")
		}
		return errors.InternalError("failed to delete task", err)
	}

	return nil
}

// ListByUser retrieves tasks for a user with optional filtering
func (s *TaskService) ListByUser(ctx context.Context, userID uuid.UUID, filter repository.TaskFilter) ([]*model.Task, int64, error) {
	// Validate pagination parameters
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20 // Default limit
	}

	tasks, total, err := s.taskRepo.ListByUser(ctx, userID, filter)
	if err != nil {
		return nil, 0, errors.InternalError("failed to fetch tasks", err)
	}

	return tasks, total, nil
}

// GetOverdueTasks retrieves all overdue tasks for a user
func (s *TaskService) GetOverdueTasks(ctx context.Context, userID uuid.UUID) ([]*model.Task, error) {
	// Get all overdue tasks
	allOverdue, err := s.taskRepo.FindOverdue(ctx)
	if err != nil {
		return nil, errors.InternalError("failed to fetch overdue tasks", err)
	}

	// Filter by user
	userOverdue := make([]*model.Task, 0)
	for _, task := range allOverdue {
		if task.UserID == userID {
			userOverdue = append(userOverdue, task)
		}
	}

	return userOverdue, nil
}

// verifyOwnership checks if the requesting user owns the task
func (s *TaskService) verifyOwnership(ctx context.Context, taskID, userID uuid.UUID) (*model.Task, error) {
	task, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		if err == model.ErrTaskNotFound {
			return nil, errors.NotFoundError("task")
		}
		return nil, errors.InternalError("failed to fetch task", err)
	}

	if task.UserID != userID {
		return nil, errors.ForbiddenError("not authorized to access this task")
	}

	return task, nil
}
