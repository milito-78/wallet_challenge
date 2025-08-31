package migration

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// RunMigrations runs all pending migrations
func RunMigrations(db *sql.DB, logger *slog.Logger) error {
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		logger.Error("Error creating migration driver", "err", err)
		return fmt.Errorf("error creating migration driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"mysql",
		driver,
	)
	if err != nil {
		logger.Error("Error creating migration instance", "err", err)
		return fmt.Errorf("error creating migration instance: %w", err)
	}

	if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		logger.Error("Error running migrations", "err", err)
		return fmt.Errorf("error running migrations: %w", err)
	}

	logger.Info("Migrations completed successfully")
	return nil
}

// RollbackMigrations rolls back the last migration
func RollbackMigrations(db *sql.DB, logger *slog.Logger) error {
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		logger.Error("Error creating migration driver", "err", err)
		return fmt.Errorf("error creating migration driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"mysql",
		driver,
	)
	if err != nil {
		logger.Error("Error creating migration instance", "err", err)
		return fmt.Errorf("error creating migration instance: %w", err)
	}

	if err := m.Steps(-1); err != nil {
		logger.Error("Error rolling back migration", "err", err)
		return fmt.Errorf("error rolling back migration: %w", err)
	}

	logger.Info("Migration rollback completed successfully")
	return nil
}
