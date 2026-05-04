package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func migrateDeprecatedCmd() *cobra.Command {
	var (
		compFile string
		primDir  string
		output   string
		dryRun   bool
	)

	cmd := &cobra.Command{
		Use:   "deprecated",
		Short: "Auto-replace deprecated primitives with their replacements",
		RunE: func(cmd *cobra.Command, args []string) error {
			reg := primitives.NewRegistry()
			primFiles, _ := filepath.Glob(filepath.Join(primDir, "*.json"))
			for _, f := range primFiles {
				data, err := os.ReadFile(f)
				if err != nil {
					continue
				}
				var p primitives.Primitive
				if err := json.Unmarshal(data, &p); err != nil || p.ID == "" {
					continue
				}
				reg.Register(&p)
			}

			data, err := os.ReadFile(compFile)
			if err != nil {
				return fmt.Errorf("failed to read composition: %w", err)
			}

			var wrapper struct {
				Composition compose.CompositionTree `json:"composition"`
			}
			if err := json.Unmarshal(data, &wrapper); err != nil {
				var tree compose.CompositionTree
				if err2 := json.Unmarshal(data, &tree); err2 != nil {
					return fmt.Errorf("failed to parse composition: %w", err)
				}
				wrapper.Composition = tree
			}

			now := time.Now().UTC()
			replacements := 0

			// Replace deprecated root
			replacements += replaceDeprecatedInstance(&wrapper.Composition.Root.Primitive, reg, now, dryRun)

			// Replace deprecated children
			replacements += replaceDeprecatedChildren(wrapper.Composition.Root.Children, reg, now, dryRun)

			if dryRun {
				fmt.Printf("🔍 Dry-run: would replace %d deprecated primitive(s)\n", replacements)
			} else {
				fmt.Printf("✅ Replaced %d deprecated primitive(s)\n", replacements)
			}

			if replacements > 0 && !dryRun {
				outFile := output
				if outFile == "" {
					outFile = compFile
				}
				outData, _ := json.MarshalIndent(map[string]interface{}{
					"composition": wrapper.Composition,
				}, "", "  ")
				if err := os.WriteFile(outFile, outData, 0644); err != nil {
					return fmt.Errorf("failed to write output: %w", err)
				}
				fmt.Printf("  Output written to: %s\n", outFile)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&compFile, "file", "", "Composition JSON file (required)")
	cmd.Flags().StringVar(&primDir, "primitives", "src/primitives", "Primitives directory")
	cmd.Flags().StringVar(&output, "output", "", "Output file (defaults to input file)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview changes without applying")
	cmd.MarkFlagRequired("file")

	return cmd
}

func replaceDeprecatedInstance(primID *string, reg *primitives.Registry, now time.Time, dryRun bool) int {
	p, ok := reg.Get(*primID)
	if !ok {
		return 0
	}

	state := p.GetDeprecationState(now)
	if state == primitives.DeprecationNone {
		return 0
	}

	if p.Metadata == nil || p.Metadata.ReplacementID == "" {
		if !dryRun {
			fmt.Printf("  ⚠ %s is deprecated but has no replacement_id\n", *primID)
		}
		return 0
	}

	// Verify replacement exists
	if _, ok := reg.Get(p.Metadata.ReplacementID); !ok {
		if !dryRun {
			fmt.Printf("  ⚠ Replacement %q for %q not found in registry\n", p.Metadata.ReplacementID, *primID)
		}
		return 0
	}

	fmt.Printf("  %s → %s\n", *primID, p.Metadata.ReplacementID)
	if !dryRun {
		*primID = p.Metadata.ReplacementID
	}
	return 1
}

func replaceDeprecatedChildren(children []compose.ChildAssignment, reg *primitives.Registry, now time.Time, dryRun bool) int {
	count := 0
	for i := range children {
		count += replaceDeprecatedInstance(&children[i].Primitive, reg, now, dryRun)
		if len(children[i].Children) > 0 {
			count += replaceDeprecatedChildren(children[i].Children, reg, now, dryRun)
		}
	}
	return count
}
