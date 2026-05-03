package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/primitivelayers/primitivelayers/internal/tokens"
	"github.com/spf13/cobra"
)

func tokensCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tokens",
		Short: "Manage design tokens (import, sync, validate)",
	}

	cmd.AddCommand(tokensImportCmd())
	cmd.AddCommand(tokensSyncCmd())
	cmd.AddCommand(tokensValidateCmd())

	return cmd
}

func tokensImportCmd() *cobra.Command {
	var (
		format string
		output string
	)

	cmd := &cobra.Command{
		Use:   "import <file>",
		Short: "Import design tokens from file",
		Long:  "Import tokens from W3C DTCG, Style Dictionary, or Figma Variables formats.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("failed to read file: %w", err)
			}

			if format == "" {
				format = inferFormat(args[0])
			}

			var result *tokens.ImportResult
			switch format {
			case "w3c":
				result, err = tokens.ImportW3C(data)
			case "style-dictionary", "sd":
				result, err = tokens.ImportStyleDictionary(data)
			case "figma":
				result, err = tokens.ImportFigma(data)
			default:
				return fmt.Errorf("unsupported format: %s (use w3c, style-dictionary, or figma)", format)
			}

			if err != nil {
				return fmt.Errorf("import failed: %w", err)
			}

			fmt.Printf("✅ Imported %d tokens from %s format\n", result.Imported, format)
			if result.Skipped > 0 {
				fmt.Printf("  Skipped: %d\n", result.Skipped)
			}
			for _, w := range result.Warnings {
				fmt.Printf("  ⚠ %s\n", w)
			}

			// Print summary by type
			typeCounts := make(map[tokens.TokenType]int)
			for _, t := range result.TokenSet.Tokens {
				typeCounts[t.Type]++
			}
			for tt, count := range typeCounts {
				fmt.Printf("  %s: %d tokens\n", tt, count)
			}

			if output != "" {
				outData, _ := json.MarshalIndent(result.TokenSet, "", "  ")
				if err := os.WriteFile(output, outData, 0644); err != nil {
					return fmt.Errorf("failed to write output: %w", err)
				}
				fmt.Printf("  Written to: %s\n", output)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&format, "format", "", "Token format: w3c, style-dictionary, figma (auto-detected if omitted)")
	cmd.Flags().StringVar(&output, "output", "", "Output file for normalized tokens")

	return cmd
}

func tokensSyncCmd() *cobra.Command {
	var (
		baseline string
		current  string
	)

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Detect drift between token sets",
		RunE: func(cmd *cobra.Command, args []string) error {
			baseData, err := os.ReadFile(baseline)
			if err != nil {
				return fmt.Errorf("failed to read baseline: %w", err)
			}
			currData, err := os.ReadFile(current)
			if err != nil {
				return fmt.Errorf("failed to read current: %w", err)
			}

			var baseSet, currSet tokens.TokenSet
			if err := json.Unmarshal(baseData, &baseSet); err != nil {
				return fmt.Errorf("failed to parse baseline tokens: %w", err)
			}
			if err := json.Unmarshal(currData, &currSet); err != nil {
				return fmt.Errorf("failed to parse current tokens: %w", err)
			}

			drift := tokens.DetectDrift(&baseSet, &currSet)

			if !drift.HasDrift {
				fmt.Println("✅ No drift detected. Tokens are in sync.")
				return nil
			}

			fmt.Println("⚠ Token drift detected:")
			if len(drift.Added) > 0 {
				fmt.Printf("  Added (%d):\n", len(drift.Added))
				for _, a := range drift.Added {
					fmt.Printf("    + %s\n", a)
				}
			}
			if len(drift.Removed) > 0 {
				fmt.Printf("  Removed (%d):\n", len(drift.Removed))
				for _, r := range drift.Removed {
					fmt.Printf("    - %s\n", r)
				}
			}
			if len(drift.Modified) > 0 {
				fmt.Printf("  Modified (%d):\n", len(drift.Modified))
				for _, m := range drift.Modified {
					fmt.Printf("    ~ %s\n", m)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&baseline, "baseline", "", "Baseline token set file (required)")
	cmd.Flags().StringVar(&current, "current", "", "Current token set file (required)")
	cmd.MarkFlagRequired("baseline")
	cmd.MarkFlagRequired("current")

	return cmd
}

func tokensValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <file>",
		Short: "Validate a token set",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("failed to read file: %w", err)
			}

			var tokenSet tokens.TokenSet
			if err := json.Unmarshal(data, &tokenSet); err != nil {
				return fmt.Errorf("failed to parse token set: %w", err)
			}

			errors := tokens.ValidateTokens(&tokenSet)
			if len(errors) == 0 {
				fmt.Printf("✅ Token set %q is valid (%d tokens)\n", tokenSet.Name, len(tokenSet.Tokens))
				return nil
			}

			fmt.Printf("❌ Token set %q has %d errors:\n", tokenSet.Name, len(errors))
			for _, e := range errors {
				fmt.Printf("  ✗ %s\n", e)
			}
			return fmt.Errorf("%d validation errors found", len(errors))
		},
	}
}

func inferFormat(filename string) string {
	base := filepath.Base(filename)
	switch {
	case contains(base, "figma"):
		return "figma"
	case contains(base, "style-dictionary") || contains(base, "sd"):
		return "style-dictionary"
	default:
		return "w3c"
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
