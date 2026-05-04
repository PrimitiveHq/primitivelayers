package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/diff"
	"github.com/spf13/cobra"
)

func diffCmd() *cobra.Command {
	var (
		jsonOutput bool
		pr         bool
		name       string
	)

	cmd := &cobra.Command{
		Use:   "diff <old-composition> <new-composition>",
		Short: "Compute structural diff between two compositions",
		Long:  "Compare two composition files and show add/remove/move/modify operations.",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			oldTree, err := loadCompositionTree(args[0])
			if err != nil {
				return fmt.Errorf("failed to load old composition: %w", err)
			}
			newTree, err := loadCompositionTree(args[1])
			if err != nil {
				return fmt.Errorf("failed to load new composition: %w", err)
			}

			result := diff.DiffCompositions(oldTree, newTree)

			if pr {
				compName := name
				if compName == "" {
					compName = args[1]
				}
				fmt.Print(diff.PRComment(result, compName))
				return nil
			}

			if jsonOutput {
				data, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Print(diff.RenderMarkdown(result))
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	cmd.Flags().BoolVar(&pr, "pr", false, "Format output as a GitHub PR comment")
	cmd.Flags().StringVar(&name, "name", "", "Composition name for PR comment")

	return cmd
}

func loadCompositionTree(file string) (*compose.CompositionTree, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	// Try wrapped format first
	var wrapper struct {
		Composition compose.CompositionTree `json:"composition"`
	}
	if err := json.Unmarshal(data, &wrapper); err == nil && wrapper.Composition.Root.Primitive != "" {
		return &wrapper.Composition, nil
	}

	// Try direct format
	var tree compose.CompositionTree
	if err := json.Unmarshal(data, &tree); err != nil {
		return nil, fmt.Errorf("failed to parse composition: %w", err)
	}
	return &tree, nil
}
