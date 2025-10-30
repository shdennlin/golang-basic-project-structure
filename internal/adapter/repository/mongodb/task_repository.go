package mongodb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
)

const taskCollection = "tasks"

// MongoTaskRepository implements repository.TaskRepository using MongoDB
type MongoTaskRepository struct {
	db *mongo.Database
}

// NewMongoTaskRepository creates a new MongoDB task repository
func NewMongoTaskRepository(db *mongo.Database) repository.TaskRepository {
	return &MongoTaskRepository{db: db}
}

// Create creates a new task in MongoDB
func (r *MongoTaskRepository) Create(ctx context.Context, task *model.Task) error {
	doc, err := ToTaskDocument(task)
	if err != nil {
		return fmt.Errorf("failed to convert task to document: %w", err)
	}

	doc.ID = primitive.NewObjectID()

	_, err = r.db.Collection(taskCollection).InsertOne(ctx, doc)
	if err != nil {
		return mapMongoTaskError(err)
	}

	return nil
}

// FindByID retrieves a task by its unique identifier
func (r *MongoTaskRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	var doc TaskDocument

	filter := bson.M{"uuid": id.String()}
	err := r.db.Collection(taskCollection).FindOne(ctx, filter).Decode(&doc)
	if err != nil {
		return nil, mapMongoTaskError(err)
	}

	return ToTaskDomain(&doc)
}

// ListByUser retrieves tasks for a specific user with optional filtering
func (r *MongoTaskRepository) ListByUser(ctx context.Context, userID uuid.UUID, filter repository.TaskFilter) ([]*model.Task, int64, error) {
	// Build base filter
	queryFilter := bson.M{"user_id": userID.String()}

	// Apply TaskFilter
	queryFilter = applyMongoTaskFilter(queryFilter, filter)

	// Count total matching tasks
	total, err := r.db.Collection(taskCollection).CountDocuments(ctx, queryFilter)
	if err != nil {
		return nil, 0, mapMongoTaskError(err)
	}

	// Set up pagination options
	findOptions := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(filter.Offset)).
		SetLimit(int64(filter.Limit))

	// Find tasks
	cursor, err := r.db.Collection(taskCollection).Find(ctx, queryFilter, findOptions)
	if err != nil {
		return nil, 0, mapMongoTaskError(err)
	}
	defer cursor.Close(ctx)

	// Decode results
	var docs []TaskDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, 0, mapMongoTaskError(err)
	}

	// Convert to domain models
	tasks := make([]*model.Task, 0, len(docs))
	for _, doc := range docs {
		task, err := ToTaskDomain(&doc)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to convert task document: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, total, nil
}

// Update updates an existing task's information
func (r *MongoTaskRepository) Update(ctx context.Context, task *model.Task) error {
	// Check immutability rules
	if !task.CanBeModified() {
		return model.ErrTaskImmutable
	}

	doc, err := ToTaskDocument(task)
	if err != nil {
		return fmt.Errorf("failed to convert task to document: %w", err)
	}

	filter := bson.M{"uuid": task.ID.String()}
	update := bson.M{
		"$set": bson.M{
			"title":        doc.Title,
			"description":  doc.Description,
			"status":       doc.Status,
			"priority":     doc.Priority,
			"due_date":     doc.DueDate,
			"completed_at": doc.CompletedAt,
			"updated_at":   doc.UpdatedAt,
		},
	}

	result, err := r.db.Collection(taskCollection).UpdateOne(ctx, filter, update)
	if err != nil {
		return mapMongoTaskError(err)
	}

	if result.MatchedCount == 0 {
		return model.ErrTaskNotFound
	}

	return nil
}

// Delete performs a hard delete of the task
func (r *MongoTaskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	filter := bson.M{"uuid": id.String()}

	result, err := r.db.Collection(taskCollection).DeleteOne(ctx, filter)
	if err != nil {
		return mapMongoTaskError(err)
	}

	if result.DeletedCount == 0 {
		return model.ErrTaskNotFound
	}

	return nil
}

// FindOverdue retrieves all tasks that are past their due date and not completed/cancelled
func (r *MongoTaskRepository) FindOverdue(ctx context.Context) ([]*model.Task, error) {
	now := time.Now()

	filter := bson.M{
		"due_date": bson.M{"$lt": now},
		"status": bson.M{
			"$nin": []string{
				string(model.TaskStatusCompleted),
				string(model.TaskStatusCancelled),
			},
		},
	}

	// Sort by due date ascending
	findOptions := options.Find().SetSort(bson.M{"due_date": 1})

	cursor, err := r.db.Collection(taskCollection).Find(ctx, filter, findOptions)
	if err != nil {
		return nil, mapMongoTaskError(err)
	}
	defer cursor.Close(ctx)

	// Decode results
	var docs []TaskDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, mapMongoTaskError(err)
	}

	// Convert to domain models
	tasks := make([]*model.Task, 0, len(docs))
	for _, doc := range docs {
		task, err := ToTaskDomain(&doc)
		if err != nil {
			return nil, fmt.Errorf("failed to convert task document: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

// applyMongoTaskFilter applies TaskFilter conditions to a MongoDB filter
func applyMongoTaskFilter(filter bson.M, taskFilter repository.TaskFilter) bson.M {
	// Status filter
	if taskFilter.Status != nil {
		filter["status"] = string(*taskFilter.Status)
	}

	// Priority filter
	if taskFilter.Priority != nil {
		filter["priority"] = string(*taskFilter.Priority)
	}

	// Due date range filters
	dueDateFilter := bson.M{}
	if taskFilter.DueBefore != nil {
		dueDateFilter["$lt"] = *taskFilter.DueBefore
	}
	if taskFilter.DueAfter != nil {
		dueDateFilter["$gt"] = *taskFilter.DueAfter
	}
	if len(dueDateFilter) > 0 {
		filter["due_date"] = dueDateFilter
	}

	return filter
}

// mapMongoTaskError maps MongoDB errors to domain errors
func mapMongoTaskError(err error) error {
	if err == nil {
		return nil
	}

	// No documents found
	if err == mongo.ErrNoDocuments {
		return model.ErrTaskNotFound
	}

	// Duplicate key error
	if mongo.IsDuplicateKeyError(err) ||
	   strings.Contains(err.Error(), "E11000") ||
	   strings.Contains(err.Error(), "duplicate key") {
		return fmt.Errorf("duplicate key error: %w", err)
	}

	// Generic database error
	return fmt.Errorf("mongodb error: %w", err)
}
