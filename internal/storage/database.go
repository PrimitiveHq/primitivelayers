package storage

import (
	"database/sql"
	"fmt"
	"strings"
)

// OpenDatabase opens a database connection from a URL.
// Supported schemes: sqlite://<path>, memory:// (for testing).
// PostgreSQL support (postgres://) is planned for multi-node deployments.
func OpenDatabase(databaseURL string) (*sql.DB, error) {
	if databaseURL == "" || databaseURL == "memory://" {
		return nil, fmt.Errorf("no database URL provided, using in-memory stores")
	}

	if strings.HasPrefix(databaseURL, "sqlite://") {
		path := strings.TrimPrefix(databaseURL, "sqlite://")
		db, err := sql.Open("sqlite3", path)
		if err != nil {
			return nil, fmt.Errorf("failed to open SQLite database: %w", err)
		}
		// Enable WAL mode for better concurrent read performance
		db.Exec("PRAGMA journal_mode=WAL")
		db.Exec("PRAGMA foreign_keys=ON")
		return db, nil
	}

	if strings.HasPrefix(databaseURL, "postgres://") || strings.HasPrefix(databaseURL, "postgresql://") {
		return nil, fmt.Errorf("PostgreSQL support is planned but not yet implemented; use sqlite:// for single-node deployments")
	}

	return nil, fmt.Errorf("unsupported database URL scheme: %s", databaseURL)
}

// MigrateAll runs all schema migrations on the given database.
func MigrateAll(db *sql.DB) error {
	if err := migrateRegistrySchema(db); err != nil {
		return fmt.Errorf("registry migration failed: %w", err)
	}
	if err := migrateSnapshotSchema(db); err != nil {
		return fmt.Errorf("snapshot migration failed: %w", err)
	}
	if err := migratePolicySchema(db); err != nil {
		return fmt.Errorf("policy migration failed: %w", err)
	}
	return nil
}
