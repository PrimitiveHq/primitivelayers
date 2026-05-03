package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/lint"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func lintCmd() *cobra.Command {
	var (
		configFile string
		format     string
		primDir    string
		fix        bool
	)

	cmd := &cobra.Command{
		Use:   "lint <composition-file>",
		Short: "Lint compositions for anti-patterns and best practices",
		Long:  "Run static analysis on composition files to detect issues beyond schema validation.",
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

			data, err := os.ReadFile(args[0])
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

			engine := lint.NewEngine(reg)
			if configFile != "" {
				config, err := lint.LoadConfig(configFile)
				if err != nil {
					return fmt.Errorf("failed to load lint config: %w", err)
				}
				engine.SetConfig(config)
			}

			result := engine.Run(&wrapper.Composition)

			switch format {
			case "json":
				data, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(data))
			case "sarif":
				data, _ := lint.FormatSARIF(result)
				fmt.Println(string(data))
			default:
				printLintResult(result, fix)
			}

			if result.ErrorCount > 0 {
				return fmt.Errorf("%d lint errors found", result.ErrorCount)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&configFile, "config", "", "Lint config file (.pllintrc.json)")
	cmd.Flags().StringVar(&format, "format", "text", "Output format: text, json, sarif")
	cmd.Flags().StringVar(&primDir, "primitives", "src/primitives", "Primitives directory")
	cmd.Flags().BoolVar(&fix, "fix", false, "Apply auto-fixes (experimental)")

	return cmd
}

func printLintResult(result *lint.LintResult, showFixes bool) {
	if len(result.Diagnostics) == 0 {
		fmt.Println("✅ No lint issues found!")
		return
	}

	fmt.Printf("🔍 Lint Results: %d issues (%d errors, %d warnings, %d info)\n\n",
		len(result.Diagnostics), result.ErrorCount, result.WarningCount, result.InfoCount)

	for _, d := range result.Diagnostics {
		icon := "ℹ"
		switch d.Severity {
		case lint.SeverityError:
			icon = "❌"
		case lint.SeverityWarning:
			icon = "⚠"
		case lint.SeverityHint:
			icon = "💡"
		}

		path := ""
		if d.Path != "" {
			path = fmt.Sprintf(" at %s", d.Path)
		}
		fmt.Printf("  %s [%s] %s%s\n", icon, d.RuleID, d.Message, path)

		if showFixes && d.Fix != nil {
			fmt.Printf("    🔧 Fix: %s\n", d.Fix.Description)
		}
	}

	if result.FixableCount > 0 {
		fmt.Printf("\n  %d issues are auto-fixable. Run with --fix to apply.\n", result.FixableCount)
	}
}
