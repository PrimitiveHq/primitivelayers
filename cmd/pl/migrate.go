package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/storage"
	plversion "github.com/primitivelayers/primitivelayers/internal/version"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func migrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run migrations (database or composition schema)",
		Long:  "Create or update database schema, or migrate compositions using a migration plan.",
	}

	cmd.AddCommand(migrateDBCmd())
	cmd.AddCommand(migrateCompositionsCmd())
	cmd.AddCommand(migratePlanCmd())
	cmd.AddCommand(migrateDeprecatedCmd())

	return cmd
}

func migrateDBCmd() *cobra.Command {
	var databaseURL string

	cmd := &cobra.Command{
		Use:   "db",
		Short: "Run database schema migrations",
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

func migrateCompositionsCmd() *cobra.Command {
	var (
		planFile string
		compFile string
		output   string
		dryRun   bool
	)

	cmd := &cobra.Command{
		Use:   "compositions",
		Short: "Apply migration plan to compositions",
		Long:  "Apply a migration plan to stored compositions with optional dry-run mode.",
		RunE: func(cmd *cobra.Command, args []string) error {
			planData, err := os.ReadFile(planFile)
			if err != nil {
				return fmt.Errorf("failed to read migration plan: %w", err)
			}

			plan, err := plversion.LoadMigrationPlan(planData)
			if err != nil {
				return fmt.Errorf("invalid migration plan: %w", err)
			}

			compData, err := os.ReadFile(compFile)
			if err != nil {
				return fmt.Errorf("failed to read composition: %w", err)
			}

			var wrapper struct {
				Composition compose.CompositionTree `json:"composition"`
			}
			if err := json.Unmarshal(compData, &wrapper); err != nil {
				var tree compose.CompositionTree
				if err2 := json.Unmarshal(compData, &tree); err2 != nil {
					return fmt.Errorf("failed to parse composition: %w", err)
				}
				wrapper.Composition = tree
			}

			result := plversion.Migrate(&wrapper.Composition, plan, dryRun)

			if dryRun {
				fmt.Println("🔍 Dry-run migration results:")
			} else {
				fmt.Println("✅ Migration results:")
			}
			fmt.Printf("  Applied: %d transformations\n", result.Applied)
			fmt.Printf("  Skipped: %d transformations\n", result.Skipped)
			fmt.Printf("  Success: %v\n", result.Success)

			for _, w := range result.Warnings {
				fmt.Printf("  ⚠ %s\n", w)
			}
			for _, e := range result.Errors {
				fmt.Printf("  ✗ %s\n", e)
			}

			if result.Success && !dryRun && output != "" {
				outData, _ := json.MarshalIndent(map[string]interface{}{
					"composition": result.After,
				}, "", "  ")
				if err := os.WriteFile(output, outData, 0644); err != nil {
					return fmt.Errorf("failed to write output: %w", err)
				}
				fmt.Printf("  Output written to: %s\n", output)
			}

			if !result.Success {
				return fmt.Errorf("migration failed with errors")
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&planFile, "plan", "", "Migration plan JSON file (required)")
	cmd.Flags().StringVar(&compFile, "file", "", "Composition JSON file (required)")
	cmd.Flags().StringVar(&output, "output", "", "Output file for migrated composition")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview changes without applying")
	cmd.MarkFlagRequired("plan")
	cmd.MarkFlagRequired("file")

	return cmd
}

func migratePlanCmd() *cobra.Command {
	var (
		oldFile string
		newFile string
		output  string
	)

	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Generate a migration plan from two primitive versions",
		RunE: func(cmd *cobra.Command, args []string) error {
			oldData, err := os.ReadFile(oldFile)
			if err != nil {
				return fmt.Errorf("failed to read old primitive: %w", err)
			}
			newData, err := os.ReadFile(newFile)
			if err != nil {
				return fmt.Errorf("failed to read new primitive: %w", err)
			}

			// Use the full primitive structures for change detection
			var oldP, newP primitives.Primitive
			if err := json.Unmarshal(oldData, &oldP); err != nil {
				return fmt.Errorf("failed to parse old primitive: %w", err)
			}
			if err := json.Unmarshal(newData, &newP); err != nil {
				return fmt.Errorf("failed to parse new primitive: %w", err)
			}

			changes := plversion.DetectChanges(&oldP, &newP)
			plan := plversion.GenerateMigrationPlan(changes, oldP.ID, oldP.Version, newP.Version)

			planJSON, _ := plversion.SaveMigrationPlan(plan)

			if output != "" {
				if err := os.WriteFile(output, planJSON, 0644); err != nil {
					return fmt.Errorf("failed to write plan: %w", err)
				}
				fmt.Printf("Migration plan written to: %s\n", output)
			} else {
				fmt.Println(string(planJSON))
			}

			fmt.Printf("\n📋 Plan summary: %d transformations, breaking=%v, auto-migratable=%v\n",
				len(plan.Transformations), plan.Breaking, plan.AutoMigratable)
			return nil
		},
	}

	cmd.Flags().StringVar(&oldFile, "old", "", "Old primitive JSON file (required)")
	cmd.Flags().StringVar(&newFile, "new", "", "New primitive JSON file (required)")
	cmd.Flags().StringVar(&output, "output", "", "Output file for migration plan")
	cmd.MarkFlagRequired("old")
	cmd.MarkFlagRequired("new")

	return cmd
}
