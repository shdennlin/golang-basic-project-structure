-- Rollback migration: Drop initial schema
-- Created: 2025-10-29
-- Description: Drops all tables, indexes, triggers, and functions created in 000001_init_schema.up.sql

-- Drop triggers
DROP TRIGGER IF EXISTS update_tasks_updated_at ON tasks;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

-- Drop trigger function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables in reverse order of dependencies
DROP TABLE IF EXISTS attachments;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS users;

-- Drop UUID extension (only if not used by other schemas)
-- DROP EXTENSION IF EXISTS "uuid-ossp";
-- Note: Commented out to avoid breaking other schemas that might use UUID
