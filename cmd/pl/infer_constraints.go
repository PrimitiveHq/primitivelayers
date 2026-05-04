package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/inference"
	"github.com/spf13/cobra"
)

func inferConstraintsCmd() *cobra.Command {
	var (
		compDir       string
		jsonOutput    bool
		minFrequency  int
		minConfidence float64
	)

	cmd := &cobra.Command{
		Use:   "infer-constraints",
		Short: "Mine patterns from compositions and suggest constraints",
		Long:  "Analyze validated compositions to discover structural patterns and suggest constraints.",
		RunE: func(cmd *cobra.Command, args []string) error {
			files, err := filepath.Glob(filepath.Join(compDir, "*.json"))
			if err != nil {
				return fmt.Errorf("failed to glob compositions: %w", err)
			}

			if len(files) == 0 {
				fmt.Println("No composition files found in", compDir)
				return nil
			}

			var compositions []*compose.CompositionTree
			for _, f := range files {
				data, err := os.ReadFile(f)
				if err != nil {
					continue
				}

				var wrapper struct {
					Composition compose.CompositionTree `json:"composition"`
				}
				if err := json.Unmarshal(data, &wrapper); err == nil && wrapper.Composition.Root.Primitive != "" {
					compositions = append(compositions, &wrapper.Composition)
					continue
				}

				var tree compose.CompositionTree
				if err := json.Unmarshal(data, &tree); err == nil && tree.Root.Primitive != "" {
					compositions = append(compositions, &tree)
				}
			}

			if len(compositions) == 0 {
				fmt.Println("No valid compositions found.")
				return nil
			}

			engine := inference.NewEngine()
			engine.SetMinFrequency(minFrequency)
			engine.SetMinConfidence(minConfidence)

			result := engine.Analyze(compositions)

			if jsonOutput {
				data, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("📊 Constraint Inference Report\n")
			fmt.Printf("   Compositions analyzed: %d\n", result.Summary.CompositionsAnalyzed)
			fmt.Printf("   Patterns found: %d\n", result.Summary.PatternsFound)
			fmt.Printf("   Suggestions: %d\n\n", result.Summary.SuggestionsGenerated)

			if len(result.Patterns) > 0 {
				fmt.Println("Discovered Patterns:")
				for _, p := range result.Patterns {
					fmt.Printf("  • [%s] %s (confidence: %.0f%%, frequency: %d)\n",
						p.Type, p.Description, p.Confidence*100, p.Frequency)
				}
				fmt.Println()
			}

			if len(result.Suggestions) > 0 {
				fmt.Println("Suggested Constraints:")
				for i, s := range result.Suggestions {
					fmt.Printf("  %d. %s.%s = %v\n", i+1, s.PrimitiveID, s.ConstraintType, s.Value)
					fmt.Printf("     Confidence: %.0f%% | Evidence: %d | %s\n",
						s.Confidence*100, s.Evidence, s.Reason)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&compDir, "dir", "compositions", "Directory containing composition files")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	cmd.Flags().IntVar(&minFrequency, "min-frequency", 2, "Minimum pattern frequency")
	cmd.Flags().Float64Var(&minConfidence, "min-confidence", 0.5, "Minimum confidence threshold (0.0-1.0)")

	return cmd
}
