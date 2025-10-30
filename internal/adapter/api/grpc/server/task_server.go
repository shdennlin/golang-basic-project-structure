package server

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	taskv1 "github.com/shdennlin/golang-basic-project-structure/api/proto/task/v1"
	"github.com/shdennlin/golang-basic-project-structure/internal/application/service"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
	"github.com/shdennlin/golang-basic-project-structure/pkg/errors"
)

// TaskServer implements the gRPC TaskService
type TaskServer struct {
	taskv1.UnimplementedTaskServiceServer
	taskService       *service.TaskService
	attachmentService *service.AttachmentService
	logger            *zerolog.Logger
}

// NewTaskServer creates a new TaskServer
func NewTaskServer(taskService *service.TaskService, attachmentService *service.AttachmentService, logger *zerolog.Logger) *TaskServer {
	return &TaskServer{
		taskService:       taskService,
		attachmentService: attachmentService,
		logger:            logger,
	}
}

// CreateTask creates a new task
func (s *TaskServer) CreateTask(ctx context.Context, req *taskv1.CreateTaskRequest) (*taskv1.TaskResponse, error) {
	// Get user ID from context (set by auth interceptor)
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to get user ID from context")
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	// Validate request
	if req.Title == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}

	// Convert priority
	priority := s.protoToModelPriority(req.Priority)

	// Convert due date
	var dueDate *time.Time
	if req.DueDate != nil {
		t := req.DueDate.AsTime()
		dueDate = &t
	}

	// Create task
	task, err := s.taskService.Create(ctx, userID, req.Title, req.Description, priority, dueDate)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to create task")
		return nil, s.handleServiceError(err)
	}

	s.logger.Info().
		Str("task_id", task.ID.String()).
		Str("user_id", userID.String()).
		Msg("Task created via gRPC")

	return &taskv1.TaskResponse{
		Task: s.modelToProtoTask(task),
	}, nil
}

// GetTask retrieves a task by ID
func (s *TaskServer) GetTask(ctx context.Context, req *taskv1.GetTaskRequest) (*taskv1.TaskResponse, error) {
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	taskID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid task ID format")
	}

	task, err := s.taskService.GetByID(ctx, taskID, userID)
	if err != nil {
		s.logger.Error().Err(err).Str("task_id", req.Id).Msg("Failed to get task")
		return nil, s.handleServiceError(err)
	}

	return &taskv1.TaskResponse{
		Task: s.modelToProtoTask(task),
	}, nil
}

// ListTasks retrieves tasks for the authenticated user
func (s *TaskServer) ListTasks(ctx context.Context, req *taskv1.ListTasksRequest) (*taskv1.ListTasksResponse, error) {
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	// Build filter
	filter := repository.TaskFilter{
		Offset: int(req.Offset),
		Limit:  int(req.Limit),
	}

	if req.Limit == 0 {
		filter.Limit = 10
	}

	// Convert status filter
	if req.Status != taskv1.TaskStatus_TASK_STATUS_UNSPECIFIED {
		status := s.protoToModelStatus(req.Status)
		filter.Status = &status
	}

	// Convert priority filter
	if req.Priority != taskv1.TaskPriority_TASK_PRIORITY_UNSPECIFIED {
		priority := s.protoToModelPriority(req.Priority)
		filter.Priority = &priority
	}

	tasks, total, err := s.taskService.ListByUser(ctx, userID, filter)
	if err != nil {
		s.logger.Error().Err(err).Msg("Failed to list tasks")
		return nil, s.handleServiceError(err)
	}

	protoTasks := make([]*taskv1.Task, len(tasks))
	for i, task := range tasks {
		protoTasks[i] = s.modelToProtoTask(task)
	}

	return &taskv1.ListTasksResponse{
		Tasks:  protoTasks,
		Total:  total,
		Offset: req.Offset,
		Limit:  int32(filter.Limit),
	}, nil
}

// UpdateTask updates an existing task
func (s *TaskServer) UpdateTask(ctx context.Context, req *taskv1.UpdateTaskRequest) (*taskv1.TaskResponse, error) {
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	taskID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid task ID format")
	}

	// Prepare optional fields
	var title *string
	if req.Title != "" {
		title = &req.Title
	}

	var description *string
	if req.Description != "" {
		description = &req.Description
	}

	var priority *model.TaskPriority
	if req.Priority != taskv1.TaskPriority_TASK_PRIORITY_UNSPECIFIED {
		p := s.protoToModelPriority(req.Priority)
		priority = &p
	}

	var dueDate *time.Time
	if req.DueDate != nil {
		t := req.DueDate.AsTime()
		dueDate = &t
	}

	task, err := s.taskService.Update(ctx, taskID, userID, title, description, priority, dueDate)
	if err != nil {
		s.logger.Error().Err(err).Str("task_id", req.Id).Msg("Failed to update task")
		return nil, s.handleServiceError(err)
	}

	s.logger.Info().Str("task_id", req.Id).Msg("Task updated via gRPC")

	return &taskv1.TaskResponse{
		Task: s.modelToProtoTask(task),
	}, nil
}

// DeleteTask deletes a task
func (s *TaskServer) DeleteTask(ctx context.Context, req *taskv1.DeleteTaskRequest) (*emptypb.Empty, error) {
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	taskID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid task ID format")
	}

	if err := s.taskService.Delete(ctx, taskID, userID); err != nil {
		s.logger.Error().Err(err).Str("task_id", req.Id).Msg("Failed to delete task")
		return nil, s.handleServiceError(err)
	}

	s.logger.Info().Str("task_id", req.Id).Msg("Task deleted via gRPC")

	return &emptypb.Empty{}, nil
}

// ListAttachments lists all attachments for a task
func (s *TaskServer) ListAttachments(ctx context.Context, req *taskv1.ListAttachmentsRequest) (*taskv1.ListAttachmentsResponse, error) {
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	taskID, err := uuid.Parse(req.TaskId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid task ID format")
	}

	attachments, err := s.attachmentService.ListByTask(ctx, taskID, userID)
	if err != nil {
		s.logger.Error().Err(err).Str("task_id", req.TaskId).Msg("Failed to list attachments")
		return nil, s.handleServiceError(err)
	}

	protoAttachments := make([]*taskv1.Attachment, len(attachments))
	for i, attachment := range attachments {
		protoAttachments[i] = s.modelToProtoAttachment(attachment)
	}

	return &taskv1.ListAttachmentsResponse{
		Attachments: protoAttachments,
	}, nil
}

// GetAttachmentDownloadURL returns a download URL for an attachment
func (s *TaskServer) GetAttachmentDownloadURL(ctx context.Context, req *taskv1.GetAttachmentRequest) (*taskv1.AttachmentURLResponse, error) {
	userID, err := s.getUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}

	attachmentID, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid attachment ID format")
	}

	// Get attachment metadata to verify access
	attachment, err := s.attachmentService.GetByID(ctx, attachmentID, userID)
	if err != nil {
		s.logger.Error().Err(err).Str("attachment_id", req.Id).Msg("Failed to get attachment")
		return nil, s.handleServiceError(err)
	}

	// Generate download URL (in production, this would be a signed URL)
	// For now, return a simple URL pattern
	downloadURL := "/api/v1/attachments/" + attachment.ID.String() + "/download"

	return &taskv1.AttachmentURLResponse{
		Url:       downloadURL,
		ExpiresAt: timestamppb.Now(), // In production, set actual expiration
	}, nil
}

// Helper: getUserIDFromContext extracts user ID from gRPC context
func (s *TaskServer) getUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	userIDStr, ok := ctx.Value("user_id").(string)
	if !ok || userIDStr == "" {
		return uuid.Nil, errors.NewAuthError("user ID not found in context")
	}
	return uuid.Parse(userIDStr)
}

// Helper: handleServiceError converts service errors to gRPC status codes
func (s *TaskServer) handleServiceError(err error) error {
	if errors.IsValidation(err) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	if errors.IsAuth(err) {
		return status.Error(codes.Unauthenticated, err.Error())
	}
	if errors.IsNotFound(err) {
		return status.Error(codes.NotFound, err.Error())
	}
	if errors.IsInternal(err) {
		return status.Error(codes.Internal, "internal server error")
	}
	return status.Error(codes.Unknown, "unknown error")
}

// Helper: modelToProtoTask converts domain model Task to proto Task
func (s *TaskServer) modelToProtoTask(task *model.Task) *taskv1.Task {
	protoTask := &taskv1.Task{
		Id:          task.ID.String(),
		UserId:      task.UserID.String(),
		Title:       task.Title,
		Description: task.Description,
		Status:      s.modelToProtoStatus(task.Status),
		Priority:    s.modelToProtoPriority(task.Priority),
		CreatedAt:   timestamppb.New(task.CreatedAt),
		UpdatedAt:   timestamppb.New(task.UpdatedAt),
	}

	if task.DueDate != nil {
		protoTask.DueDate = timestamppb.New(*task.DueDate)
	}

	if task.CompletedAt != nil {
		protoTask.CompletedAt = timestamppb.New(*task.CompletedAt)
	}

	return protoTask
}

// Helper: modelToProtoAttachment converts domain model Attachment to proto Attachment
func (s *TaskServer) modelToProtoAttachment(attachment *model.Attachment) *taskv1.Attachment {
	return &taskv1.Attachment{
		Id:         attachment.ID.String(),
		TaskId:     attachment.TaskID.String(),
		FileName:   attachment.FileName,
		FileSize:   attachment.FileSize,
		MimeType:   attachment.MimeType,
		UploadedBy: attachment.UploadedBy.String(),
		CreatedAt:  timestamppb.New(attachment.CreatedAt),
	}
}

// Helper: modelToProtoStatus converts domain TaskStatus to proto TaskStatus
func (s *TaskServer) modelToProtoStatus(status model.TaskStatus) taskv1.TaskStatus {
	switch status {
	case model.TaskStatusPending:
		return taskv1.TaskStatus_TASK_STATUS_PENDING
	case model.TaskStatusInProgress:
		return taskv1.TaskStatus_TASK_STATUS_IN_PROGRESS
	case model.TaskStatusCompleted:
		return taskv1.TaskStatus_TASK_STATUS_COMPLETED
	case model.TaskStatusCancelled:
		return taskv1.TaskStatus_TASK_STATUS_CANCELLED
	default:
		return taskv1.TaskStatus_TASK_STATUS_UNSPECIFIED
	}
}

// Helper: protoToModelStatus converts proto TaskStatus to domain TaskStatus
func (s *TaskServer) protoToModelStatus(status taskv1.TaskStatus) model.TaskStatus {
	switch status {
	case taskv1.TaskStatus_TASK_STATUS_PENDING:
		return model.TaskStatusPending
	case taskv1.TaskStatus_TASK_STATUS_IN_PROGRESS:
		return model.TaskStatusInProgress
	case taskv1.TaskStatus_TASK_STATUS_COMPLETED:
		return model.TaskStatusCompleted
	case taskv1.TaskStatus_TASK_STATUS_CANCELLED:
		return model.TaskStatusCancelled
	default:
		return model.TaskStatusPending
	}
}

// Helper: modelToProtoPriority converts domain TaskPriority to proto TaskPriority
func (s *TaskServer) modelToProtoPriority(priority model.TaskPriority) taskv1.TaskPriority {
	switch priority {
	case model.TaskPriorityLow:
		return taskv1.TaskPriority_TASK_PRIORITY_LOW
	case model.TaskPriorityMedium:
		return taskv1.TaskPriority_TASK_PRIORITY_MEDIUM
	case model.TaskPriorityHigh:
		return taskv1.TaskPriority_TASK_PRIORITY_HIGH
	case model.TaskPriorityUrgent:
		return taskv1.TaskPriority_TASK_PRIORITY_URGENT
	default:
		return taskv1.TaskPriority_TASK_PRIORITY_UNSPECIFIED
	}
}

// Helper: protoToModelPriority converts proto TaskPriority to domain TaskPriority
func (s *TaskServer) protoToModelPriority(priority taskv1.TaskPriority) model.TaskPriority {
	switch priority {
	case taskv1.TaskPriority_TASK_PRIORITY_LOW:
		return model.TaskPriorityLow
	case taskv1.TaskPriority_TASK_PRIORITY_MEDIUM:
		return model.TaskPriorityMedium
	case taskv1.TaskPriority_TASK_PRIORITY_HIGH:
		return model.TaskPriorityHigh
	case taskv1.TaskPriority_TASK_PRIORITY_URGENT:
		return model.TaskPriorityUrgent
	default:
		return model.TaskPriorityMedium
	}
}
