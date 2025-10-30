package mongodb

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/shdennlin/golang-basic-project-structure/internal/domain/model"
	"github.com/shdennlin/golang-basic-project-structure/internal/domain/repository"
)

const userCollection = "users"

// MongoUserRepository implements repository.UserRepository using MongoDB
type MongoUserRepository struct {
	db *mongo.Database
}

// NewMongoUserRepository creates a new MongoDB user repository
func NewMongoUserRepository(db *mongo.Database) repository.UserRepository {
	return &MongoUserRepository{db: db}
}

// Create creates a new user in MongoDB
func (r *MongoUserRepository) Create(ctx context.Context, user *model.User) error {
	doc, err := ToUserDocument(user)
	if err != nil {
		return fmt.Errorf("failed to convert user to document: %w", err)
	}

	doc.ID = primitive.NewObjectID()

	_, err = r.db.Collection(userCollection).InsertOne(ctx, doc)
	if err != nil {
		return mapMongoUserError(err)
	}

	return nil
}

// FindByID retrieves a user by their unique identifier
func (r *MongoUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var doc UserDocument

	filter := bson.M{"uuid": id.String()}
	err := r.db.Collection(userCollection).FindOne(ctx, filter).Decode(&doc)
	if err != nil {
		return nil, mapMongoUserError(err)
	}

	return ToUserDomain(&doc)
}

// FindByEmail retrieves a user by their email address (case-insensitive)
func (r *MongoUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var doc UserDocument

	// Case-insensitive regex search
	filter := bson.M{
		"email": bson.M{
			"$regex":   fmt.Sprintf("^%s$", regexp.QuoteMeta(email)),
			"$options": "i", // case-insensitive
		},
	}

	err := r.db.Collection(userCollection).FindOne(ctx, filter).Decode(&doc)
	if err != nil {
		return nil, mapMongoUserError(err)
	}

	return ToUserDomain(&doc)
}

// Update updates an existing user's information
func (r *MongoUserRepository) Update(ctx context.Context, user *model.User) error {
	doc, err := ToUserDocument(user)
	if err != nil {
		return fmt.Errorf("failed to convert user to document: %w", err)
	}

	filter := bson.M{"uuid": user.ID.String()}
	update := bson.M{
		"$set": bson.M{
			"email":         doc.Email,
			"name":          doc.Name,
			"password_hash": doc.PasswordHash,
			"is_active":     doc.IsActive,
			"updated_at":    doc.UpdatedAt,
			"last_login_at": doc.LastLoginAt,
		},
	}

	result, err := r.db.Collection(userCollection).UpdateOne(ctx, filter, update)
	if err != nil {
		return mapMongoUserError(err)
	}

	if result.MatchedCount == 0 {
		return model.ErrUserNotFound
	}

	return nil
}

// Delete performs a soft delete by setting IsActive to false
func (r *MongoUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	filter := bson.M{"uuid": id.String()}
	update := bson.M{
		"$set": bson.M{
			"is_active": false,
		},
	}

	result, err := r.db.Collection(userCollection).UpdateOne(ctx, filter, update)
	if err != nil {
		return mapMongoUserError(err)
	}

	if result.MatchedCount == 0 {
		return model.ErrUserNotFound
	}

	return nil
}

// List retrieves a paginated list of users
func (r *MongoUserRepository) List(ctx context.Context, offset, limit int) ([]*model.User, int64, error) {
	// Count total users
	total, err := r.db.Collection(userCollection).CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, mapMongoUserError(err)
	}

	// Set up pagination options
	findOptions := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(offset)).
		SetLimit(int64(limit))

	// Find users
	cursor, err := r.db.Collection(userCollection).Find(ctx, bson.M{}, findOptions)
	if err != nil {
		return nil, 0, mapMongoUserError(err)
	}
	defer cursor.Close(ctx)

	// Decode results
	var docs []UserDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, 0, mapMongoUserError(err)
	}

	// Convert to domain models
	users := make([]*model.User, 0, len(docs))
	for _, doc := range docs {
		user, err := ToUserDomain(&doc)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to convert user document: %w", err)
		}
		users = append(users, user)
	}

	return users, total, nil
}

// mapMongoUserError maps MongoDB errors to domain errors
func mapMongoUserError(err error) error {
	if err == nil {
		return nil
	}

	// No documents found
	if err == mongo.ErrNoDocuments {
		return model.ErrUserNotFound
	}

	// Duplicate key error (E11000)
	if mongo.IsDuplicateKeyError(err) ||
	   strings.Contains(err.Error(), "E11000") ||
	   strings.Contains(err.Error(), "duplicate key") {
		return model.ErrDuplicateEmail
	}

	// Generic database error
	return fmt.Errorf("mongodb error: %w", err)
}
