package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/scoring"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func scoreCmd() *cobra.Command {
	var (
		jsonOutput bool
		primDir    string
		threshold  float64
		compare    string
	)

	cmd := &cobra.Command{
		Use:   "score <composition-file>",
		Short: "Compute cost and complexity score for a composition",
		Args:  cobra.ExactArgs(1),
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

			tree, err := loadScoreComposition(args[0])
			if err != nil {
				return fmt.Errorf("failed to load composition: %w", err)
			}

			score := scoring.ScoreComposition(tree, reg)

			// Compare with previous snapshot
			if compare != "" {
				oldTree, err := loadScoreComposition(compare)
				if err != nil {
					return fmt.Errorf("failed to load comparison composition: %w", err)
				}
				oldScore := scoring.ScoreComposition(oldTree, reg)

				if jsonOutput {
					data, _ := json.MarshalIndent(map[string]interface{}{
						"current":  score,
						"previous": oldScore,
						"delta":    score.Overall - oldScore.Overall,
					}, "", "  ")
					fmt.Println(string(data))
				} else {
					fmt.Print(scoring.FormatCLI(score))
					delta := score.Overall - oldScore.Overall
					direction := "↑"
					if delta < 0 {
						direction = "↓"
						delta = -delta
					}
					fmt.Printf("\n  Trend: %s %.1f (vs %s)\n", direction, delta, compare)
				}
			} else if jsonOutput {
				data, _ := json.MarshalIndent(score, "", "  ")
				fmt.Println(string(data))
			} else {
				fmt.Print(scoring.FormatCLI(score))
			}

			if threshold > 0 && score.Overall > threshold {
				return fmt.Errorf("score %.1f exceeds threshold %.1f", score.Overall, threshold)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	cmd.Flags().StringVar(&primDir, "primitives", "src/primitives", "Primitives directory")
	cmd.Flags().Float64Var(&threshold, "threshold", 0, "Fail if score exceeds threshold (for CI gates)")
	cmd.Flags().StringVar(&compare, "compare", "", "Compare with a previous composition snapshot")

	return cmd
}

func loadScoreComposition(file string) (*compose.CompositionTree, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Composition compose.CompositionTree `json:"composition"`
	}
	if err := json.Unmarshal(data, &wrapper); err == nil && wrapper.Composition.Root.Primitive != "" {
		return &wrapper.Composition, nil
	}

	var tree compose.CompositionTree
	if err := json.Unmarshal(data, &tree); err != nil {
		return nil, fmt.Errorf("failed to parse composition: %w", err)
	}
	return &tree, nil
}
