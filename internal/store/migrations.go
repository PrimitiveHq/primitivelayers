// Deprecated: This package is not actively used. It depends on PostgreSQL (pgx)
// which is not part of the current architecture.
package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrations contains the ordered SQL statements to set up the database schema.
var Migrations = []string{
	`CREATE TABLE IF NOT EXISTS publishers (
		id         TEXT PRIMARY KEY,
		name       TEXT NOT NULL,
		email      TEXT NOT NULL,
		url        TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS primitive_sets (
		id           TEXT PRIMARY KEY,
		publisher_id TEXT NOT NULL REFERENCES publishers(id),
		name         TEXT NOT NULL,
		version      TEXT NOT NULL,
		description  TEXT,
		primitives   JSONB NOT NULL,
		created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,

	`CREATE TABLE IF NOT EXISTS primitives (
		id          TEXT NOT NULL,
		name        TEXT NOT NULL,
		type        TEXT NOT NULL,
		version     TEXT NOT NULL,
		description TEXT,
		input_schema  JSONB,
		output_schema JSONB,
		constraints   JSONB,
		created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (id, version)
	)`,

	`CREATE TABLE IF NOT EXISTS primitive_versions (
		primitive_id TEXT NOT NULL,
		version      TEXT NOT NULL,
		changelog    TEXT,
		deprecated   BOOLEAN DEFAULT FALSE,
		published_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (primitive_id, version)
	)`,

	`CREATE TABLE IF NOT EXISTS compositions (
		id          TEXT PRIMARY KEY,
		name        TEXT NOT NULL,
		description TEXT,
		children    JSONB NOT NULL,
		created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`,
}

// RunMigrations executes all migrations in order.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	for i, m := range Migrations {
		if _, err := pool.Exec(ctx, m); err != nil {
			return fmt.Errorf("migration %d failed: %w", i, err)
		}
	}
	return nil
}
