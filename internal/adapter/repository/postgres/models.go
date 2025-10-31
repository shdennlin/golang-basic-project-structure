package postgres

import (
	"time"

	"github.com/google/uuid"
)

// UserModel represents the User table in PostgreSQL
type UserModel struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Email        string     `gorm:"type:varchar(255);uniqueIndex:idx_users_email;not null"`
	Name         string     `gorm:"type:varchar(100);not null"`
	PasswordHash string     `gorm:"column:password_hash;type:varchar(255);not null"`
	IsActive     bool       `gorm:"type:boolean;default:true;not null;index:idx_users_is_active"`
	CreatedAt    time.Time  `gorm:"type:timestamp;not null;index:idx_users_created_at,sort:desc"`
	UpdatedAt    time.Time  `gorm:"type:timestamp;not null"`
	LastLoginAt  *time.Time `gorm:"type:timestamp"`
}

// TableName specifies the table name for UserModel
func (UserModel) TableName() string {
	return "users"
}

// TaskModel represents the Task table in PostgreSQL
type TaskModel struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index:idx_tasks_user_id;index:idx_tasks_user_status"`
	Title       string     `gorm:"type:varchar(200);not null"`
	Description string     `gorm:"type:text"`
	Status      string     `gorm:"type:varchar(20);not null;default:'PENDING';index:idx_tasks_status;index:idx_tasks_user_status"`
	Priority    string     `gorm:"type:varchar(20);not null;default:'MEDIUM';index:idx_tasks_priority"`
	DueDate     *time.Time `gorm:"type:timestamp;index:idx_tasks_due_date"`
	CompletedAt *time.Time `gorm:"type:timestamp"`
	CreatedAt   time.Time  `gorm:"type:timestamp;not null;index:idx_tasks_created_at,sort:desc"`
	UpdatedAt   time.Time  `gorm:"type:timestamp;not null"`
}

// TableName specifies the table name for TaskModel
func (TaskModel) TableName() string {
	return "tasks"
}

// AttachmentModel represents the Attachment table in PostgreSQL
type AttachmentModel struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	TaskID     uuid.UUID `gorm:"type:uuid;not null;index:idx_attachments_task_id"`
	FileName   string    `gorm:"type:varchar(255);not null"`
	FileSize   int64     `gorm:"type:bigint;not null"`
	MimeType   string    `gorm:"type:varchar(100);not null"`
	StorageKey string    `gorm:"type:varchar(500);not null;uniqueIndex:idx_attachments_storage_key"`
	UploadedBy uuid.UUID `gorm:"type:uuid;not null;index:idx_attachments_uploaded_by"`
	CreatedAt  time.Time `gorm:"type:timestamp;not null;index:idx_attachments_created_at"`
}

// TableName specifies the table name for AttachmentModel
func (AttachmentModel) TableName() string {
	return "attachments"
}
