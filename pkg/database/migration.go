package database

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/sirupsen/logrus"
)

type Migration struct {
	Version int
	Name    string
	Up      string
	Down    string
}

type MigrationManager struct {
	db         *PostgresDB
	migrations []Migration
}

func NewMigrationManager(db *PostgresDB) *MigrationManager {
	return &MigrationManager{
		db:         db,
		migrations: make([]Migration, 0),
	}
}

func (mm *MigrationManager) AddMigration(migration Migration) {
	mm.migrations = append(mm.migrations, migration)
	// Sort migrations by version
	sort.Slice(mm.migrations, func(i, j int) bool {
		return mm.migrations[i].Version < mm.migrations[j].Version
	})
}

func (mm *MigrationManager) createMigrationsTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := mm.db.Exec(query)
	return err
}

func (mm *MigrationManager) getAppliedMigrations() (map[int]bool, error) {
	applied := make(map[int]bool)

	rows, err := mm.db.Query("SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return applied, err
	}
	defer rows.Close()

	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return applied, err
		}
		applied[version] = true
	}

	return applied, nil
}

func (mm *MigrationManager) markMigrationApplied(version int) error {
	query := "INSERT INTO schema_migrations (version) VALUES ($1)"
	_, err := mm.db.Exec(query, version)
	return err
}

func (mm *MigrationManager) markMigrationRolledBack(version int) error {
	query := "DELETE FROM schema_migrations WHERE version = $1"
	_, err := mm.db.Exec(query, version)
	return err
}

func (mm *MigrationManager) Up() error {
	if err := mm.createMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	applied, err := mm.getAppliedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	for _, migration := range mm.migrations {
		if applied[migration.Version] {
			logrus.Debugf("Migration %d (%s) already applied", migration.Version, migration.Name)
			continue
		}

		logrus.Infof("Applying migration %d: %s", migration.Version, migration.Name)

		// Start transaction
		tx, err := mm.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction for migration %d: %w", migration.Version, err)
		}

		// Execute migration
		if _, err := tx.Exec(migration.Up); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %d: %w", migration.Version, err)
		}

		// Mark migration as applied
		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", migration.Version); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to mark migration %d as applied: %w", migration.Version, err)
		}

		// Commit transaction
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %d: %w", migration.Version, err)
		}

		logrus.Infof("Successfully applied migration %d: %s", migration.Version, migration.Name)
	}

	return nil
}

func (mm *MigrationManager) Down(targetVersion int) error {
	if err := mm.createMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	applied, err := mm.getAppliedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Sort migrations in descending order for rollback
	sort.Slice(mm.migrations, func(i, j int) bool {
		return mm.migrations[i].Version > mm.migrations[j].Version
	})

	for _, migration := range mm.migrations {
		if migration.Version <= targetVersion {
			break
		}

		if !applied[migration.Version] {
			logrus.Debugf("Migration %d (%s) not applied, skipping", migration.Version, migration.Name)
			continue
		}

		logrus.Infof("Rolling back migration %d: %s", migration.Version, migration.Name)

		// Start transaction
		tx, err := mm.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction for migration %d: %w", migration.Version, err)
		}

		// Execute rollback
		if _, err := tx.Exec(migration.Down); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute rollback for migration %d: %w", migration.Version, err)
		}

		// Remove migration from applied list
		if _, err := tx.Exec("DELETE FROM schema_migrations WHERE version = $1", migration.Version); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to remove migration %d from applied list: %w", migration.Version, err)
		}

		// Commit transaction
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit rollback for migration %d: %w", migration.Version, err)
		}

		logrus.Infof("Successfully rolled back migration %d: %s", migration.Version, migration.Name)
	}

	return nil
}

func (mm *MigrationManager) Status() error {
	if err := mm.createMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	applied, err := mm.getAppliedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	logrus.Info("Migration Status:")
	logrus.Info("================")

	for _, migration := range mm.migrations {
		status := "PENDING"
		if applied[migration.Version] {
			status = "APPLIED"
		}
		logrus.Infof("%d: %s - %s", migration.Version, migration.Name, status)
	}

	return nil
}

// Parse migration files (simple implementation)
func ParseMigrationFile(filename string) (*Migration, error) {
	// Extract version and name from filename
	// Expected format: 001_initial_schema.up.sql or 001_initial_schema.down.sql
	basename := filepath.Base(filename)
	parts := strings.Split(basename, "_")

	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid migration filename format: %s", filename)
	}

	version, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid migration version: %s", parts[0])
	}

	// Extract name (remove version and extension)
	nameParts := strings.Split(basename, "_")
	nameParts = nameParts[1:] // Remove version
	nameWithExt := strings.Join(nameParts, "_")

	// Remove .up.sql or .down.sql
	name := strings.TrimSuffix(nameWithExt, ".up.sql")
	name = strings.TrimSuffix(name, ".down.sql")

	return &Migration{
		Version: version,
		Name:    name,
	}, nil
}
