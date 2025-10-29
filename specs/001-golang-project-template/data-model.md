# Data Model: Task Management Example Application

**Feature**: Modern Golang Project Template
**Phase**: 1 (Design & Contracts)
**Date**: 2025-10-29

## Purpose

This document defines the domain model for the example Task Management application used to demonstrate architectural patterns in the Go project template. The model is intentionally simple to keep focus on architecture patterns while being realistic enough to demonstrate real-world concerns like relationships, validation, and state management.

## Domain Entities

### User

Represents a user of the task management system.

**Attributes**:
- `ID` (UUID): Unique identifier
- `Email` (string): User's email address (unique, required)
- `Name` (string): User's display name (required, 2-100 characters)
- `PasswordHash` (string): Bcrypt hashed password (internal only, never exposed in APIs)
- `IsActive` (boolean): Whether the user account is active (default: true)
- `CreatedAt` (timestamp): When the user was created
- `UpdatedAt` (timestamp): When the user was last updated
- `LastLoginAt` (timestamp, nullable): When the user last logged in

**Relationships**:
- Has many `Task` (one-to-many)
- Has many `Attachment` through tasks

**Validation Rules**:
- Email must be valid format (RFC 5322)
- Email must be unique across all users
- Name must be 2-100 characters
- Name cannot be empty or whitespace only
- Password must be at least 8 characters (before hashing)
- IsActive defaults to true

**Invariants**:
- Once created, user ID never changes
- Email can be changed but must remain unique
- Password updates require current password validation (security)
- Deleted users are soft-deleted (IsActive = false), not hard-deleted

**State Transitions**:
- **Created** → **Active**: User signs up and verifies email
- **Active** → **Inactive**: User deactivates account
- **Inactive** → **Active**: User reactivates account

**Business Rules**:
- Users cannot be permanently deleted (data retention for audit)
- Inactive users cannot create or update tasks
- Email uniqueness is case-insensitive

---

### Task

Represents a task/todo item in the system.

**Attributes**:
- `ID` (UUID): Unique identifier
- `UserID` (UUID): Foreign key to User (required, indexed)
- `Title` (string): Task title (required, 1-200 characters)
- `Description` (text): Detailed description (optional, max 5000 characters)
- `Status` (enum): Current status (PENDING, IN_PROGRESS, COMPLETED, CANCELLED)
- `Priority` (enum): Task priority (LOW, MEDIUM, HIGH, URGENT)
- `DueDate` (timestamp, nullable): When the task is due
- `CompletedAt` (timestamp, nullable): When the task was completed
- `CreatedAt` (timestamp): When the task was created
- `UpdatedAt` (timestamp): When the task was last updated

**Relationships**:
- Belongs to `User` (many-to-one, required)
- Has many `Attachment` (one-to-many)

**Validation Rules**:
- Title must be 1-200 characters
- Title cannot be empty or whitespace only
- Description cannot exceed 5000 characters
- Status must be one of: PENDING, IN_PROGRESS, COMPLETED, CANCELLED
- Priority must be one of: LOW, MEDIUM, HIGH, URGENT
- DueDate, if set, must be in the future (for new tasks)
- CompletedAt can only be set when Status is COMPLETED
- UserID must reference an existing, active user

**Invariants**:
- Once created, task ID never changes
- Tasks cannot change owner (UserID is immutable after creation)
- CompletedAt timestamp is set automatically when status changes to COMPLETED
- Completed tasks cannot be re-opened (must create new task)

**State Transitions**:
```
PENDING → IN_PROGRESS → COMPLETED
  ↓           ↓            ↑
CANCELLED ← CANCELLED  (cannot reopen)
```

Valid transitions:
- PENDING → IN_PROGRESS
- PENDING → CANCELLED
- IN_PROGRESS → COMPLETED
- IN_PROGRESS → CANCELLED
- Any status → CANCELLED (cancellation always allowed)

Invalid transitions (will be rejected):
- COMPLETED → any other status (completed is final)
- CANCELLED → any other status (cancelled is final)

**Business Rules**:
- Only the task owner (UserID) can update or delete the task
- Completing a task automatically sets CompletedAt timestamp
- Overdue tasks (DueDate < now and Status != COMPLETED) can be queried
- Tasks cannot be assigned to inactive users
- Cancelled tasks retain all data for audit purposes

---

### Attachment

Represents a file attached to a task.

**Attributes**:
- `ID` (UUID): Unique identifier
- `TaskID` (UUID): Foreign key to Task (required, indexed)
- `FileName` (string): Original file name (required, 1-255 characters)
- `FileSize` (int64): File size in bytes (required, max 10MB)
- `MimeType` (string): File MIME type (required, e.g., "image/png")
- `StorageKey` (string): Object storage key/path (required, unique)
- `UploadedBy` (UUID): Foreign key to User who uploaded (required)
- `CreatedAt` (timestamp): When the file was uploaded

**Relationships**:
- Belongs to `Task` (many-to-one, required)
- Uploaded by `User` (many-to-one, required)

**Validation Rules**:
- FileName must be 1-255 characters
- FileName must have valid extension
- FileSize must be > 0 and ≤ 10MB (10,485,760 bytes)
- MimeType must be in allowed list (images, PDFs, documents)
- StorageKey must be unique across all attachments
- TaskID must reference an existing task
- UploadedBy must reference an existing, active user

**Invariants**:
- Once uploaded, attachment ID never changes
- Attachments cannot be modified, only deleted
- Deleting attachment removes file from storage
- Deleting task cascades to delete all attachments

**Allowed File Types**:
- Images: image/jpeg, image/png, image/gif, image/webp
- Documents: application/pdf, application/msword, application/vnd.openxmlformats-officedocument.wordprocessingml.document
- Spreadsheets: application/vnd.ms-excel, application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
- Text: text/plain, text/markdown

**Business Rules**:
- Only task owner or attachment uploader can delete attachment
- Total attachments per task limited to 10
- File virus scanning recommended (not implemented in template)
- Attachments are immutable after upload

---

## Enumerations

### TaskStatus

Represents the current state of a task.

**Values**:
- `PENDING`: Task created but not started
- `IN_PROGRESS`: Task is being worked on
- `COMPLETED`: Task finished successfully
- `CANCELLED`: Task cancelled/abandoned

**Default**: PENDING

---

### TaskPriority

Represents the importance level of a task.

**Values**:
- `LOW`: Can be done when time permits
- `MEDIUM`: Normal priority
- `HIGH`: Should be completed soon
- `URGENT`: Needs immediate attention

**Default**: MEDIUM

---

## Database Schema

### PostgreSQL Schema

```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMP,

    CONSTRAINT email_format CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),
    CONSTRAINT name_length CHECK (char_length(name) >= 2 AND char_length(name) <= 100)
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_is_active ON users(is_active);

-- Tasks table
CREATE TABLE tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    priority VARCHAR(20) NOT NULL DEFAULT 'MEDIUM',
    due_date TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT title_not_empty CHECK (char_length(trim(title)) > 0),
    CONSTRAINT description_length CHECK (char_length(description) <= 5000),
    CONSTRAINT valid_status CHECK (status IN ('PENDING', 'IN_PROGRESS', 'COMPLETED', 'CANCELLED')),
    CONSTRAINT valid_priority CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH', 'URGENT')),
    CONSTRAINT completed_at_logic CHECK (
        (status = 'COMPLETED' AND completed_at IS NOT NULL) OR
        (status != 'COMPLETED' AND completed_at IS NULL)
    )
);

CREATE INDEX idx_tasks_user_id ON tasks(user_id);
CREATE INDEX idx_tasks_status ON tasks(status);
CREATE INDEX idx_tasks_due_date ON tasks(due_date);
CREATE INDEX idx_tasks_created_at ON tasks(created_at DESC);

-- Attachments table
CREATE TABLE attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    storage_key VARCHAR(500) NOT NULL UNIQUE,
    uploaded_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT file_size_valid CHECK (file_size > 0 AND file_size <= 10485760),
    CONSTRAINT valid_mime_type CHECK (
        mime_type IN (
            'image/jpeg', 'image/png', 'image/gif', 'image/webp',
            'application/pdf',
            'application/msword',
            'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
            'application/vnd.ms-excel',
            'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
            'text/plain', 'text/markdown'
        )
    )
);

CREATE INDEX idx_attachments_task_id ON attachments(task_id);
CREATE INDEX idx_attachments_uploaded_by ON attachments(uploaded_by);
CREATE INDEX idx_attachments_storage_key ON attachments(storage_key);
```

---

### MongoDB Schema

For demonstrating MongoDB integration, tasks can alternatively be stored as documents:

```javascript
// Users collection
{
  _id: ObjectId(),
  email: String (unique, indexed),
  name: String,
  passwordHash: String,
  isActive: Boolean,
  createdAt: ISODate(),
  updatedAt: ISODate(),
  lastLoginAt: ISODate() | null
}

// Tasks collection (denormalized)
{
  _id: ObjectId(),
  userId: ObjectId (indexed, reference to users),
  title: String,
  description: String | null,
  status: String, // enum: PENDING, IN_PROGRESS, COMPLETED, CANCELLED
  priority: String, // enum: LOW, MEDIUM, HIGH, URGENT
  dueDate: ISODate() | null,
  completedAt: ISODate() | null,
  createdAt: ISODate(),
  updatedAt: ISODate(),
  attachments: [
    {
      id: String (UUID),
      fileName: String,
      fileSize: Number,
      mimeType: String,
      storageKey: String,
      uploadedBy: ObjectId,
      createdAt: ISODate()
    }
  ]
}

// Indexes
db.users.createIndex({ email: 1 }, { unique: true })
db.users.createIndex({ isActive: 1 })

db.tasks.createIndex({ userId: 1 })
db.tasks.createIndex({ status: 1 })
db.tasks.createIndex({ dueDate: 1 })
db.tasks.createIndex({ createdAt: -1 })
```

**Note**: MongoDB schema embeds attachments as sub-documents for demonstration, while PostgreSQL uses separate table with foreign keys. Both approaches are valid and demonstrate different design philosophies.

---

## Value Objects

### Email

**Purpose**: Encapsulate email validation logic

**Attributes**:
- Value (string): The email address

**Validation**:
- Must match RFC 5322 format
- Case-insensitive comparison
- Normalized to lowercase for storage

**Behavior**:
- `String()`: Returns lowercase email
- `IsValid()`: Validates format
- `Domain()`: Extracts domain portion

---

### Password

**Purpose**: Encapsulate password hashing and validation

**Attributes**:
- plaintext (transient, never stored)
- hash (stored in database)

**Validation**:
- Minimum 8 characters
- Must contain: uppercase, lowercase, number, special character (configurable)

**Behavior**:
- `Hash()`: Generate bcrypt hash
- `Verify(plaintext)`: Check password matches hash
- Cost factor: 12 (bcrypt work factor)

---

## Aggregate Roots

In Domain-Driven Design terms:

- **User**: Aggregate root (manages own consistency)
- **Task**: Aggregate root (manages Task + Attachments consistency)
- **Attachment**: Entity within Task aggregate (cannot exist without Task)

**Consistency Boundaries**:
- User operations are independent
- Task + Attachments are transactional unit (task deletion cascades to attachments)
- Cross-aggregate references use IDs only (UserID in Task)

---

## Repository Interfaces

### UserRepository

```go
type UserRepository interface {
    // Create a new user
    Create(ctx context.Context, user *User) error

    // Find user by ID
    FindByID(ctx context.Context, id UUID) (*User, error)

    // Find user by email (case-insensitive)
    FindByEmail(ctx context.Context, email string) (*User, error)

    // Update user
    Update(ctx context.Context, user *User) error

    // Delete user (soft delete: set IsActive = false)
    Delete(ctx context.Context, id UUID) error

    // List users with pagination
    List(ctx context.Context, offset, limit int) ([]*User, int64, error)
}
```

### TaskRepository

```go
type TaskRepository interface {
    // Create a new task
    Create(ctx context.Context, task *Task) error

    // Find task by ID
    FindByID(ctx context.Context, id UUID) (*Task, error)

    // List tasks by user with filters
    ListByUser(ctx context.Context, userID UUID, filter TaskFilter) ([]*Task, int64, error)

    // Update task
    Update(ctx context.Context, task *Task) error

    // Delete task (hard delete, cascades to attachments)
    Delete(ctx context.Context, id UUID) error

    // Find overdue tasks
    FindOverdue(ctx context.Context) ([]*Task, error)
}

type TaskFilter struct {
    Status    *TaskStatus
    Priority  *TaskPriority
    DueBefore *time.Time
    DueAfter  *time.Time
    Offset    int
    Limit     int
}
```

### AttachmentRepository

```go
type AttachmentRepository interface {
    // Create attachment metadata (after file uploaded to storage)
    Create(ctx context.Context, attachment *Attachment) error

    // Find attachment by ID
    FindByID(ctx context.Context, id UUID) (*Attachment, error)

    // List attachments for a task
    ListByTask(ctx context.Context, taskID UUID) ([]*Attachment, error)

    // Delete attachment (also removes from storage)
    Delete(ctx context.Context, id UUID) error
}
```

### FileStorage

```go
type FileStorage interface {
    // Upload file and return storage key
    Upload(ctx context.Context, key string, data io.Reader, mimeType string) error

    // Download file
    Download(ctx context.Context, key string) (io.ReadCloser, error)

    // Generate presigned URL for direct upload (optional)
    GenerateUploadURL(ctx context.Context, key string, mimeType string, expiry time.Duration) (string, error)

    // Generate presigned URL for download
    GenerateDownloadURL(ctx context.Context, key string, expiry time.Duration) (string, error)

    // Delete file
    Delete(ctx context.Context, key string) error
}
```

---

## Domain Events

For demonstration of event-driven patterns (optional in template):

### UserCreated

```go
type UserCreated struct {
    UserID    UUID
    Email     string
    Timestamp time.Time
}
```

### TaskCompleted

```go
type TaskCompleted struct {
    TaskID      UUID
    UserID      UUID
    CompletedAt time.Time
}
```

### AttachmentUploaded

```go
type AttachmentUploaded struct {
    AttachmentID UUID
    TaskID       UUID
    FileName     string
    Timestamp    time.Time
}
```

---

## Summary

This data model provides a realistic example for demonstrating:

1. **Clean Architecture**: Clear entity boundaries, repository interfaces
2. **Validation**: Business rules enforced at domain level
3. **State Management**: Explicit state transitions with guards
4. **Relationships**: One-to-many, foreign keys, cascading deletes
5. **Database Agnostic**: Works with PostgreSQL (relational) and MongoDB (document)
6. **Value Objects**: Email and Password encapsulation
7. **Aggregate Roots**: Clear consistency boundaries (User, Task)

The model is simple enough to understand quickly but comprehensive enough to demonstrate production patterns like soft deletes, audit timestamps, file uploads, and complex validation rules.
