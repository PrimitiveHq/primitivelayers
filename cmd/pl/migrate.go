package main

import (
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/storage"
	"github.com/spf13/cobra"
)

func migrateCmd() *cobra.Command {
	var databaseURL string

	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
		Long:  "Create or update database schema for persistent storage backends (SQLite, PostgreSQL).",
		RunE: func(cmd *cobra.Command, args []string) error {
			if databaseURL == "" {
				return fmt.Errorf("--database-url is required (e.g., sqlite://data.db)")
			}
			db, err := storage.OpenDatabase(databaseURL)
			if err != nil {
				return fmt.Errorf("failed to open database: %w", err)
			}
			defer db.Close()

			fmt.Println("Running migrations...")
			if err := storage.MigrateAll(db); err != nil {
				return fmt.Errorf("migration failed: %w", err)
			}
			fmt.Println("Migrations complete.")
			return nil
		},
	}

	cmd.Flags().StringVar(&databaseURL, "database-url", "", "Database connection URL (e.g., sqlite://data.db)")
	return cmd
}
