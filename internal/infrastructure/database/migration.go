package database

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"gorm.io/gorm"

	appLogger "github.com/shdennlin/golang-basic-project-structure/pkg/logger"
)

// MigrationConfig holds migration configuration
type MigrationConfig struct {
	MigrationsPath string // Path to migrations directory (e.g., "migrations/postgres")
	DatabaseName   string // Database name for migrations table
}

// RunMigrations executes all pending database migrations
func RunMigrations(db *gorm.DB, fs embed.FS, cfg MigrationConfig, log *appLogger.Logger) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	m, err := NewMigrator(sqlDB, fs, cfg)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %w", err)
	}
	defer m.Close()

	log.Info("Running database migrations...")

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		log.Info("No new migrations to apply")
	} else {
		log.Info("Database migrations completed successfully")
	}

	return nil
}

// RollbackMigrations rolls back the last migration
func RollbackMigrations(db *gorm.DB, fs embed.FS, cfg MigrationConfig, log *appLogger.Logger) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	m, err := NewMigrator(sqlDB, fs, cfg)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %w", err)
	}
	defer m.Close()

	log.Warn("Rolling back last database migration...")

	if err := m.Steps(-1); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to rollback migration: %w", err)
	}

	if errors.Is(err, migrate.ErrNoChange) {
		log.Info("No migrations to rollback")
	} else {
		log.Info("Migration rollback completed successfully")
	}

	return nil
}

// MigrateTo migrates to a specific version
func MigrateTo(db *gorm.DB, fs embed.FS, cfg MigrationConfig, version uint, log *appLogger.Logger) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	m, err := NewMigrator(sqlDB, fs, cfg)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %w", err)
	}
	defer m.Close()

	log.WithFields(map[string]interface{}{
		"target_version": version,
	}).Info("Migrating to specific version...")

	if err := m.Migrate(version); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to migrate to version %d: %w", version, err)
	}

	log.Info("Migration to version completed successfully")
	return nil
}

// GetMigrationVersion returns the current migration version
func GetMigrationVersion(db *gorm.DB, fs embed.FS, cfg MigrationConfig) (uint, bool, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return 0, false, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	m, err := NewMigrator(sqlDB, fs, cfg)
	if err != nil {
		return 0, false, fmt.Errorf("failed to create migrator: %w", err)
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil {
		if errors.Is(err, migrate.ErrNilVersion) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("failed to get migration version: %w", err)
	}

	return version, dirty, nil
}

// ForceMigrationVersion sets the migration version without running migrations
// Use with caution - this is for fixing dirty migrations
func ForceMigrationVersion(db *gorm.DB, fs embed.FS, cfg MigrationConfig, version int, log *appLogger.Logger) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	m, err := NewMigrator(sqlDB, fs, cfg)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %w", err)
	}
	defer m.Close()

	log.WithFields(map[string]interface{}{
		"version": version,
	}).Warn("Forcing migration version - use with caution!")

	if err := m.Force(version); err != nil {
		return fmt.Errorf("failed to force migration version: %w", err)
	}

	log.Info("Migration version forced successfully")
	return nil
}

// NewMigrator creates a new migrate instance
func NewMigrator(sqlDB *sql.DB, fs embed.FS, cfg MigrationConfig) (*migrate.Migrate, error) {
	// Create source driver from embedded filesystem
	sourceDriver, err := iofs.New(fs, cfg.MigrationsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create source driver: %w", err)
	}

	// Create database driver
	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{
		DatabaseName:          cfg.DatabaseName,
		MigrationsTable:       "schema_migrations",
		MigrationsTableQuoted: false,
		StatementTimeout:      0,
		MultiStatementEnabled: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create database driver: %w", err)
	}

	// Create migrator
	m, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", driver)
	if err != nil {
		return nil, fmt.Errorf("failed to create migrator: %w", err)
	}

	return m, nil
}
