package main

import (
	"encoding/json"
	"fmt"
	"os"

	plversion "github.com/primitivelayers/primitivelayers/internal/version"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func versionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the CLI version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("pl version %s\n", version)
		},
	}

	cmd.AddCommand(versionCheckCmd())

	return cmd
}

func versionCheckCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "check <old.json> <new.json>",
		Short: "Compare two primitive versions and recommend a semver bump",
		Long:  "Analyzes differences between two versions of a primitive definition and recommends the appropriate semantic version bump (major, minor, or patch).",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runVersionCheck(args[0], args[1], jsonOutput)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")

	return cmd
}

func runVersionCheck(oldFile, newFile string, jsonOutput bool) error {
	oldPrim, err := loadPrimitive(oldFile)
	if err != nil {
		return fmt.Errorf("failed to load old primitive %s: %w", oldFile, err)
	}

	newPrim, err := loadPrimitive(newFile)
	if err != nil {
		return fmt.Errorf("failed to load new primitive %s: %w", newFile, err)
	}

	changes := plversion.DetectChanges(oldPrim, newPrim)
	bump := plversion.RecommendedBump(changes)

	if jsonOutput {
		result := map[string]interface{}{
			"old_version":      oldPrim.Version,
			"new_version":      newPrim.Version,
			"primitive":        oldPrim.ID,
			"recommended_bump": string(bump),
			"changes":          changes,
		}
		output, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON output: %w", err)
		}
		fmt.Println(string(output))
		return nil
	}

	fmt.Printf("Primitive: %s\n", oldPrim.ID)
	fmt.Printf("Old version: %s\n", oldPrim.Version)
	fmt.Printf("New version: %s\n", newPrim.Version)
	fmt.Printf("Recommended bump: %s\n", bump)

	if len(changes) == 0 {
		fmt.Println("\nNo changes detected.")
	} else {
		fmt.Printf("\nChanges (%d):\n", len(changes))
		for _, c := range changes {
			fmt.Printf("  [%s] %s", c.Type, c.Description)
			if c.Path != "" {
				fmt.Printf(" (%s)", c.Path)
			}
			fmt.Println()
		}
	}

	return nil
}

func loadPrimitive(file string) (*primitives.Primitive, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var p primitives.Primitive
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	return &p, nil
}
