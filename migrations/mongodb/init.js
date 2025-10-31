// MongoDB Initialization Script for Task Management Application
// This script sets up collections, indexes, and validation rules
// Safe to run multiple times (idempotent)

// Switch to the target database
db = db.getSiblingDB('taskdb');

print('=== Starting MongoDB Initialization ===');

// ============================================================================
// Users Collection
// ============================================================================

print('\n[1/2] Setting up users collection...');

// Drop existing validation if present (for re-initialization)
try {
    db.runCommand({ collMod: 'users', validator: {} });
    print('  ✓ Removed existing users validation');
} catch (e) {
    // Collection doesn't exist or no validation to remove
}

// Create users collection with validation schema
db.createCollection('users', {
    validator: {
        $jsonSchema: {
            bsonType: 'object',
            required: ['email', 'name', 'passwordHash', 'isActive', 'createdAt', 'updatedAt'],
            properties: {
                email: {
                    bsonType: 'string',
                    pattern: '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\\.[A-Za-z]{2,}$',
                    description: 'Must be a valid email address (required)'
                },
                name: {
                    bsonType: 'string',
                    minLength: 2,
                    maxLength: 100,
                    description: 'Must be a string between 2 and 100 characters (required)'
                },
                passwordHash: {
                    bsonType: 'string',
                    description: 'Bcrypt password hash (required)'
                },
                isActive: {
                    bsonType: 'bool',
                    description: 'User account active status (required)'
                },
                createdAt: {
                    bsonType: 'date',
                    description: 'Creation timestamp (required)'
                },
                updatedAt: {
                    bsonType: 'date',
                    description: 'Last update timestamp (required)'
                },
                lastLoginAt: {
                    bsonType: ['date', 'null'],
                    description: 'Last login timestamp (optional)'
                }
            }
        }
    },
    validationLevel: 'strict',
    validationAction: 'error'
});

print('  ✓ Created users collection with validation rules');

// Create indexes for users
db.users.createIndex({ email: 1 }, { unique: true, name: 'idx_users_email' });
print('  ✓ Created unique index on email');

db.users.createIndex({ isActive: 1 }, { name: 'idx_users_is_active' });
print('  ✓ Created index on isActive');

print('  ✅ Users collection setup complete');

// ============================================================================
// Tasks Collection
// ============================================================================

print('\n[2/2] Setting up tasks collection...');

// Drop existing validation if present (for re-initialization)
try {
    db.runCommand({ collMod: 'tasks', validator: {} });
    print('  ✓ Removed existing tasks validation');
} catch (e) {
    // Collection doesn't exist or no validation to remove
}

// Create tasks collection with validation schema
db.createCollection('tasks', {
    validator: {
        $jsonSchema: {
            bsonType: 'object',
            required: ['userId', 'title', 'status', 'priority', 'createdAt', 'updatedAt'],
            properties: {
                userId: {
                    bsonType: 'string',
                    pattern: '^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$',
                    description: 'Must be a valid UUID (required)'
                },
                title: {
                    bsonType: 'string',
                    minLength: 1,
                    maxLength: 200,
                    description: 'Must be a non-empty string up to 200 characters (required)'
                },
                description: {
                    bsonType: ['string', 'null'],
                    maxLength: 5000,
                    description: 'Optional description up to 5000 characters'
                },
                status: {
                    enum: ['PENDING', 'IN_PROGRESS', 'COMPLETED', 'CANCELLED'],
                    description: 'Must be one of: PENDING, IN_PROGRESS, COMPLETED, CANCELLED (required)'
                },
                priority: {
                    enum: ['LOW', 'MEDIUM', 'HIGH', 'URGENT'],
                    description: 'Must be one of: LOW, MEDIUM, HIGH, URGENT (required)'
                },
                dueDate: {
                    bsonType: ['date', 'null'],
                    description: 'Optional due date'
                },
                completedAt: {
                    bsonType: ['date', 'null'],
                    description: 'Completion timestamp (set when status is COMPLETED)'
                },
                createdAt: {
                    bsonType: 'date',
                    description: 'Creation timestamp (required)'
                },
                updatedAt: {
                    bsonType: 'date',
                    description: 'Last update timestamp (required)'
                },
                attachments: {
                    bsonType: 'array',
                    description: 'Array of attached files (embedded documents)',
                    items: {
                        bsonType: 'object',
                        required: ['id', 'fileName', 'fileSize', 'mimeType', 'storageKey', 'uploadedBy', 'createdAt'],
                        properties: {
                            id: {
                                bsonType: 'string',
                                pattern: '^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$',
                                description: 'Attachment UUID (required)'
                            },
                            fileName: {
                                bsonType: 'string',
                                minLength: 1,
                                maxLength: 255,
                                description: 'Original file name (required)'
                            },
                            fileSize: {
                                bsonType: 'long',
                                minimum: 1,
                                maximum: 10485760,
                                description: 'File size in bytes, max 10MB (required)'
                            },
                            mimeType: {
                                enum: [
                                    'image/jpeg', 'image/png', 'image/gif', 'image/webp',
                                    'application/pdf',
                                    'application/msword',
                                    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
                                    'application/vnd.ms-excel',
                                    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
                                    'text/plain', 'text/markdown'
                                ],
                                description: 'Must be an allowed MIME type (required)'
                            },
                            storageKey: {
                                bsonType: 'string',
                                minLength: 1,
                                maxLength: 500,
                                description: 'Object storage key (required)'
                            },
                            uploadedBy: {
                                bsonType: 'string',
                                pattern: '^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$',
                                description: 'Uploader user UUID (required)'
                            },
                            createdAt: {
                                bsonType: 'date',
                                description: 'Upload timestamp (required)'
                            }
                        }
                    }
                }
            }
        }
    },
    validationLevel: 'strict',
    validationAction: 'error'
});

print('  ✓ Created tasks collection with validation rules');

// Create indexes for tasks
db.tasks.createIndex({ userId: 1 }, { name: 'idx_tasks_user_id' });
print('  ✓ Created index on userId');

db.tasks.createIndex({ status: 1 }, { name: 'idx_tasks_status' });
print('  ✓ Created index on status');

db.tasks.createIndex({ priority: 1 }, { name: 'idx_tasks_priority' });
print('  ✓ Created index on priority');

db.tasks.createIndex({ dueDate: 1 }, { name: 'idx_tasks_due_date' });
print('  ✓ Created index on dueDate');

db.tasks.createIndex({ createdAt: -1 }, { name: 'idx_tasks_created_at' });
print('  ✓ Created index on createdAt (descending)');

// Compound index for common queries
db.tasks.createIndex({ userId: 1, status: 1 }, { name: 'idx_tasks_user_status' });
print('  ✓ Created compound index on userId + status');

// Index for overdue tasks query
db.tasks.createIndex({ dueDate: 1, status: 1 }, { name: 'idx_tasks_overdue' });
print('  ✓ Created index for overdue tasks queries');

// Index on embedded attachments storage keys for uniqueness checking
db.tasks.createIndex({ 'attachments.storageKey': 1 }, { name: 'idx_tasks_attachments_storage_key' });
print('  ✓ Created index on attachment storage keys');

print('  ✅ Tasks collection setup complete');

// ============================================================================
// Verification
// ============================================================================

print('\n=== Verification ===');

const collections = db.getCollectionNames();
print(`Total collections: ${collections.length}`);
print(`Collections: ${collections.join(', ')}`);

const usersCount = db.users.countDocuments();
print(`\nUsers collection: ${usersCount} documents`);
const usersIndexes = db.users.getIndexes();
print(`Users indexes: ${usersIndexes.length} (${usersIndexes.map(idx => idx.name).join(', ')})`);

const tasksCount = db.tasks.countDocuments();
print(`\nTasks collection: ${tasksCount} documents`);
const tasksIndexes = db.tasks.getIndexes();
print(`Tasks indexes: ${tasksIndexes.length} (${tasksIndexes.map(idx => idx.name).join(', ')})`);

print('\n✅ MongoDB initialization complete!');
print('✅ Database is ready for use');
print('\nNext steps:');
print('  - Start the application with DATABASE_TYPE=mongodb');
print('  - Run seed script to populate example data: ./scripts/seed.sh mongodb');
print('  - Access API at http://localhost:8080 (REST) or localhost:9090 (gRPC)');
