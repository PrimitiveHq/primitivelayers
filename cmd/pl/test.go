package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	comptesting "github.com/primitivelayers/primitivelayers/internal/testing"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func testCmd() *cobra.Command {
	var (
		dir      string
		output   string
		parallel bool
		watch    bool
		primDir  string
	)

	cmd := &cobra.Command{
		Use:   "test [files...]",
		Short: "Run composition tests",
		Long:  "Execute .pltest.json test suites against compositions with assertion-based validation.",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load primitives
			reg := primitives.NewRegistry()
			primFiles, _ := filepath.Glob(filepath.Join(primDir, "*.json"))
			for _, file := range primFiles {
				data, err := os.ReadFile(file)
				if err != nil {
					continue
				}
				var p primitives.Primitive
				if err := json.Unmarshal(data, &p); err != nil {
					continue
				}
				if errs := p.Validate(); len(errs) > 0 {
					continue
				}
				reg.Register(&p)
			}

			engine := compose.NewEngine(reg)
			runner := comptesting.NewRunner(reg, engine, parallel)

			// Find test files
			var testFiles []string
			if len(args) > 0 {
				testFiles = args
			} else {
				pattern := filepath.Join(dir, "*.pltest.json")
				var err error
				testFiles, err = filepath.Glob(pattern)
				if err != nil {
					return fmt.Errorf("failed to find test files: %w", err)
				}
			}

			if len(testFiles) == 0 {
				fmt.Println("No test files found. Create *.pltest.json files to define tests.")
				return nil
			}

			return runTests(runner, testFiles, output, watch)
		},
	}

	cmd.Flags().StringVar(&dir, "dir", ".", "Directory to search for .pltest.json files")
	cmd.Flags().StringVar(&output, "output", "text", "Output format: text, tap, junit, json")
	cmd.Flags().BoolVar(&parallel, "parallel", false, "Run tests in parallel")
	cmd.Flags().BoolVar(&watch, "watch", false, "Watch for changes and re-run tests")
	cmd.Flags().StringVar(&primDir, "primitives", "src/primitives", "Directory containing primitive definitions")

	return cmd
}

func runTests(runner *comptesting.Runner, files []string, output string, watch bool) error {
	for {
		totalPassed, totalFailed, totalSkipped := 0, 0, 0
		start := time.Now()

		for _, file := range files {
			result, err := runner.RunFile(file)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %s: %s\n", file, err)
				totalFailed++
				continue
			}

			switch output {
			case "tap":
				fmt.Print(comptesting.FormatTAP(result))
			case "junit":
				fmt.Print(comptesting.FormatJUnit(result))
			case "json":
				data, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(data))
			default:
				printTextResult(result)
			}

			totalPassed += result.Passed
			totalFailed += result.Failed
			totalSkipped += result.Skipped
		}

		elapsed := time.Since(start)

		if output == "text" {
			fmt.Printf("\n─── Summary (%s) ───\n", elapsed.Round(time.Millisecond))
			fmt.Printf("  %d passed, %d failed, %d skipped\n", totalPassed, totalFailed, totalSkipped)
			if totalFailed > 0 {
				fmt.Println("  Result: FAIL")
			} else {
				fmt.Println("  Result: PASS")
			}
		}

		if !watch {
			if totalFailed > 0 {
				os.Exit(1)
			}
			return nil
		}

		fmt.Println("\nWatching for changes... (press Ctrl+C to stop)")
		time.Sleep(2 * time.Second)
	}
}

func printTextResult(result *comptesting.SuiteResult) {
	fmt.Printf("\n● %s (%s)\n", result.Name, result.Duration.Round(time.Millisecond))
	for _, r := range result.Results {
		switch r.Status {
		case "pass":
			fmt.Printf("  ✓ %s (%s)\n", r.Name, r.Duration.Round(time.Microsecond))
		case "fail":
			fmt.Printf("  ✗ %s (%s)\n", r.Name, r.Duration.Round(time.Microsecond))
			for _, e := range r.Errors {
				fmt.Printf("    → %s\n", e)
			}
		case "skip":
			fmt.Printf("  ○ %s (skipped: %s)\n", r.Name, r.Message)
		case "error":
			fmt.Printf("  ! %s (error: %s)\n", r.Name, r.Message)
		}
	}
}
