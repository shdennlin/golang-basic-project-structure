package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/shdennlin/golang-basic-project-structure/internal/application/service"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
	"github.com/rs/zerolog"
)

// TaskHandler handles task-related requests
type TaskHandler struct {
	taskService *service.TaskService
	logger      *zerolog.Logger
}

// NewTaskHandler creates a new TaskHandler
func NewTaskHandler(taskService *service.TaskService, logger *zerolog.Logger) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
		logger:      logger,
	}
}

// CreateTaskRequest represents the task creation request payload
type CreateTaskRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	Priority    *string `json:"priority,omitempty"`
	DueDate     *string `json:"due_date,omitempty"`
}

// UpdateTaskRequest represents the task update request payload
type UpdateTaskRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
	Priority    *string `json:"priority,omitempty"`
	DueDate     *string `json:"due_date,omitempty"`
}

// TaskDTO represents task data in responses
type TaskDTO struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TaskListResponse represents the task list response
type TaskListResponse struct {
	Tasks []TaskDTO `json:"tasks"`
	Total int64     `json:"total"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
}

// CreateTask creates a new task
// POST /api/v1/tasks
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user ID from JWT context (set by auth middleware)
	userID, err := h.getUserIDFromContext(r)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user ID from context")
		h.writeError(w, errors.NewAuthError("unauthorized"))
		return
	}

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error().Err(err).Msg("Failed to decode create task request")
		h.writeError(w, errors.NewValidationError("invalid request payload"))
		return
	}

	// Validate required fields
	if req.Title == "" {
		h.writeError(w, errors.NewValidationError("title is required"))
		return
	}

	// Parse optional due date
	var dueDate *time.Time
	if req.DueDate != nil {
		parsed, err := time.Parse(time.RFC3339, *req.DueDate)
		if err != nil {
			h.writeError(w, errors.NewValidationError("invalid due_date format, use RFC3339"))
			return
		}
		dueDate = &parsed
	}

	// Parse priority
	priority := model.TaskPriorityMedium
	if req.Priority != nil {
		p, err := model.ParseTaskPriority(*req.Priority)
		if err != nil {
			h.writeError(w, errors.NewValidationError("invalid priority value"))
			return
		}
		priority = p
	}

	// Prepare description
	description := ""
	if req.Description != nil {
		description = *req.Description
	}

	// Create task
	task, err := h.taskService.Create(ctx, userID, req.Title, description, priority, dueDate)
	if err != nil {
		h.logger.Error().
			Err(err).
			Str("user_id", userID.String()).
			Msg("Failed to create task")
		h.writeError(w, err)
		return
	}

	h.logger.Info().
		Str("task_id", task.ID.String()).
		Str("user_id", userID.String()).
		Msg("Task created successfully")

	h.writeJSON(w, http.StatusCreated, h.taskToDTO(task))
}

// GetTask retrieves a task by ID
// GET /api/v1/tasks/:id
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	taskID := chi.URLParam(r, "id")

	id, err := uuid.Parse(taskID)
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

	task, err := h.taskService.GetByID(ctx, id, userID)
	if err != nil {
		h.logger.Error().Err(err).Str("task_id", taskID).Msg("Failed to find task")
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, h.taskToDTO(task))
}

// ListTasks retrieves all tasks for the authenticated user with filters
// GET /api/v1/tasks?status=PENDING&priority=HIGH&page=1&limit=10
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user ID from JWT context
	userID, err := h.getUserIDFromContext(r)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user ID from context")
		h.writeError(w, errors.NewAuthError("unauthorized"))
		return
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Parse filters
	filter := repository.TaskFilter{
		Offset: offset,
		Limit:  limit,
	}

	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		status, err := model.ParseTaskStatus(statusStr)
		if err == nil {
			filter.Status = &status
		}
	}

	if priorityStr := r.URL.Query().Get("priority"); priorityStr != "" {
		priority, err := model.ParseTaskPriority(priorityStr)
		if err == nil {
			filter.Priority = &priority
		}
	}

	// List tasks
	tasks, total, err := h.taskService.ListByUser(ctx, userID, filter)
	if err != nil {
		h.logger.Error().Err(err).Str("user_id", userID.String()).Msg("Failed to list tasks")
		h.writeError(w, err)
		return
	}

	taskDTOs := make([]TaskDTO, len(tasks))
	for i, task := range tasks {
		taskDTOs[i] = h.taskToDTO(task)
	}

	h.writeJSON(w, http.StatusOK, TaskListResponse{
		Tasks: taskDTOs,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

// UpdateTask updates a task
// PATCH /api/v1/tasks/:id
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	taskID := chi.URLParam(r, "id")

	id, err := uuid.Parse(taskID)
	if err != nil {
		h.logger.Error().Err(err).Str("task_id", taskID).Msg("Invalid task ID format")
		h.writeError(w, errors.NewValidationError("invalid task ID format"))
		return
	}

	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error().Err(err).Msg("Failed to decode update task request")
		h.writeError(w, errors.NewValidationError("invalid request payload"))
		return
	}

	// Get user ID from context
	userID, err := h.getUserIDFromContext(r)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get user ID from context")
		h.writeError(w, errors.NewAuthError("unauthorized"))
		return
	}

	// Parse optional priority
	var priorityPtr *model.TaskPriority
	if req.Priority != nil {
		priority, err := model.ParseTaskPriority(*req.Priority)
		if err != nil {
			h.writeError(w, errors.NewValidationError("invalid priority value"))
			return
		}
		priorityPtr = &priority
	}

	// Parse optional due date
	var dueDatePtr *time.Time
	if req.DueDate != nil {
		parsed, err := time.Parse(time.RFC3339, *req.DueDate)
		if err != nil {
			h.writeError(w, errors.NewValidationError("invalid due_date format, use RFC3339"))
			return
		}
		dueDatePtr = &parsed
	}

	// Update task using service (handles status transitions)
	task, err := h.taskService.Update(ctx, id, userID, req.Title, req.Description, priorityPtr, dueDatePtr)
	if err != nil {
		h.logger.Error().
			Err(err).
			Str("task_id", taskID).
			Msg("Failed to update task")
		h.writeError(w, err)
		return
	}

	h.logger.Info().
		Str("task_id", taskID).
		Msg("Task updated successfully")

	h.writeJSON(w, http.StatusOK, h.taskToDTO(task))
}

// DeleteTask deletes a task
// DELETE /api/v1/tasks/:id
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	taskID := chi.URLParam(r, "id")

	id, err := uuid.Parse(taskID)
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

	if err := h.taskService.Delete(ctx, id, userID); err != nil {
		h.logger.Error().Err(err).Str("task_id", taskID).Msg("Failed to delete task")
		h.writeError(w, err)
		return
	}

	h.logger.Info().
		Str("task_id", taskID).
		Msg("Task deleted successfully")

	w.WriteHeader(http.StatusNoContent)
}

// getUserIDFromContext extracts the user ID from the request context (set by auth middleware)
func (h *TaskHandler) getUserIDFromContext(r *http.Request) (uuid.UUID, error) {
	// This will be populated by the auth middleware
	userIDStr := r.Context().Value("user_id")
	if userIDStr == nil {
		return uuid.Nil, errors.NewAuthError("user ID not found in context")
	}

	return uuid.Parse(userIDStr.(string))
}

// taskToDTO converts a Task model to TaskDTO
func (h *TaskHandler) taskToDTO(task *model.Task) TaskDTO {
	var desc *string
	if task.Description != "" {
		desc = &task.Description
	}

	return TaskDTO{
		ID:          task.ID.String(),
		UserID:      task.UserID.String(),
		Title:       task.Title,
		Description: desc,
		Status:      task.Status.String(),
		Priority:    task.Priority.String(),
		DueDate:     task.DueDate,
		CompletedAt: task.CompletedAt,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

// writeJSON writes a JSON response
func (h *TaskHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes an error response
func (h *TaskHandler) writeError(w http.ResponseWriter, err error) {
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
