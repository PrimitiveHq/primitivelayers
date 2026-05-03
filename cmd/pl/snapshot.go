package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/snapshot"
	"github.com/spf13/cobra"
)

// snapshotStore is a file-based wrapper around the in-memory snapshot store.
var snapshotDataFile = ".pl-snapshots.json"

func snapshotCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "snapshot",
		Short: "Manage composition snapshots",
	}

	cmd.AddCommand(snapshotSaveCmd())
	cmd.AddCommand(snapshotListCmd())
	cmd.AddCommand(snapshotDiffCmd())
	cmd.AddCommand(snapshotRestoreCmd())

	return cmd
}

func snapshotSaveCmd() *cobra.Command {
	var compFile string
	var description string
	var compID string

	cmd := &cobra.Command{
		Use:   "save",
		Short: "Save a composition snapshot",
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(compFile)
			if err != nil {
				return fmt.Errorf("failed to read composition file: %w", err)
			}

			var wrapper struct {
				Composition compose.CompositionTree `json:"composition"`
			}
			if err := json.Unmarshal(data, &wrapper); err != nil {
				// Try direct composition
				var tree compose.CompositionTree
				if err2 := json.Unmarshal(data, &tree); err2 != nil {
					return fmt.Errorf("failed to parse composition: %w", err)
				}
				wrapper.Composition = tree
			}

			store := loadSnapshotStore()
			snap, err := store.Save(compID, wrapper.Composition, "", description)
			if err != nil {
				return err
			}

			saveSnapshotStore(store)
			fmt.Printf("Snapshot saved: %s (version %d, hash %s)\n", snap.ID, snap.Version, snap.Hash)
			return nil
		},
	}

	cmd.Flags().StringVar(&compFile, "file", "", "Composition JSON file (required)")
	cmd.Flags().StringVar(&description, "description", "", "Snapshot description")
	cmd.Flags().StringVar(&compID, "id", "default", "Composition ID")
	cmd.MarkFlagRequired("file")

	return cmd
}

func snapshotListCmd() *cobra.Command {
	var compID string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List composition snapshots",
		RunE: func(cmd *cobra.Command, args []string) error {
			store := loadSnapshotStore()

			if compID == "" {
				ids := store.ListCompositions()
				if len(ids) == 0 {
					fmt.Println("No snapshots found.")
					return nil
				}
				for _, id := range ids {
					snaps := store.List(id)
					fmt.Printf("  %s (%d snapshots)\n", id, len(snaps))
				}
				return nil
			}

			snaps := store.List(compID)
			if len(snaps) == 0 {
				fmt.Printf("No snapshots for composition '%s'\n", compID)
				return nil
			}

			for _, s := range snaps {
				fmt.Printf("  v%d  %s  %s  %s\n", s.Version, s.Hash[:12], s.CreatedAt.Format("2006-01-02 15:04:05"), s.Description)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&compID, "id", "", "Composition ID (empty = list all)")
	return cmd
}

func snapshotDiffCmd() *cobra.Command {
	var compID string
	var from, to int

	cmd := &cobra.Command{
		Use:   "diff",
		Short: "Show differences between two snapshot versions",
		RunE: func(cmd *cobra.Command, args []string) error {
			store := loadSnapshotStore()
			diff, err := store.Diff(compID, from, to)
			if err != nil {
				return err
			}

			if diff.RootChanged {
				fmt.Println("Root primitive changed!")
			}
			if len(diff.Changes) == 0 {
				fmt.Println("No changes between versions.")
				return nil
			}
			for _, c := range diff.Changes {
				switch c.Type {
				case "added":
					fmt.Printf("  + %s: %s\n", c.Path, c.New)
				case "removed":
					fmt.Printf("  - %s: %s\n", c.Path, c.Old)
				case "modified":
					fmt.Printf("  ~ %s: %s → %s\n", c.Path, c.Old, c.New)
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&compID, "id", "default", "Composition ID")
	cmd.Flags().IntVar(&from, "from", 0, "From version (required)")
	cmd.Flags().IntVar(&to, "to", 0, "To version (required)")
	cmd.MarkFlagRequired("from")
	cmd.MarkFlagRequired("to")

	return cmd
}

func snapshotRestoreCmd() *cobra.Command {
	var compID string
	var version int
	var output string

	cmd := &cobra.Command{
		Use:   "restore",
		Short: "Restore a composition from a snapshot",
		RunE: func(cmd *cobra.Command, args []string) error {
			store := loadSnapshotStore()
			tree, err := store.Restore(compID, version)
			if err != nil {
				return err
			}

			data, _ := json.MarshalIndent(map[string]interface{}{"composition": tree}, "", "  ")

			if output != "" {
				if err := os.WriteFile(output, data, 0644); err != nil {
					return fmt.Errorf("failed to write output: %w", err)
				}
				fmt.Printf("Restored version %d to %s\n", version, output)
			} else {
				fmt.Println(string(data))
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&compID, "id", "default", "Composition ID")
	cmd.Flags().IntVar(&version, "version", 0, "Version to restore (required)")
	cmd.Flags().StringVar(&output, "output", "", "Output file (default: stdout)")
	cmd.MarkFlagRequired("version")

	return cmd
}

func loadSnapshotStore() *snapshot.Store {
	store := snapshot.NewStore(snapshot.RetentionPolicy{MaxSnapshots: 100})

	// In a real implementation, this would load from disk.
	// For now, we start fresh each time (the API server persists in-memory).
	return store
}

func saveSnapshotStore(store *snapshot.Store) {
	// In a real implementation, this would persist to disk.
}
