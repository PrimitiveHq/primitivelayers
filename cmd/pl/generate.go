package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/primitivelayers/primitivelayers/internal/generate"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func generateCmd() *cobra.Command {
	var framework string
	var inputDir string
	var outputDir string

	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate framework components from primitive definitions",
		Long:  "Generate React, Vue, or Svelte components from PrimitiveLayers primitive definitions.",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load primitives
			primDir := inputDir
			if _, err := os.Stat(filepath.Join(primDir, "src", "primitives")); err == nil {
				primDir = filepath.Join(primDir, "src", "primitives")
			}

			files, err := filepath.Glob(filepath.Join(primDir, "*.json"))
			if err != nil {
				return fmt.Errorf("failed to scan primitives: %w", err)
			}

			if len(files) == 0 {
				return fmt.Errorf("no primitive JSON files found in %s", primDir)
			}

			var prims []*primitives.Primitive
			for _, f := range files {
				data, err := os.ReadFile(f)
				if err != nil {
					fmt.Fprintf(os.Stderr, "warning: failed to read %s: %v\n", f, err)
					continue
				}
				var p primitives.Primitive
				if err := json.Unmarshal(data, &p); err != nil {
					fmt.Fprintf(os.Stderr, "warning: failed to parse %s: %v\n", f, err)
					continue
				}
				if errs := p.Validate(); len(errs) > 0 {
					fmt.Fprintf(os.Stderr, "warning: invalid primitive in %s: %v\n", f, errs[0].Message)
					continue
				}
				prims = append(prims, &p)
			}

			if len(prims) == 0 {
				return fmt.Errorf("no valid primitives found")
			}

			gen := generate.NewGenerator()
			result, err := gen.Generate(generate.GenerateRequest{
				Primitives: prims,
				Framework:  generate.Framework(framework),
				OutputDir:  outputDir,
			})
			if err != nil {
				return err
			}

			if err := os.MkdirAll(outputDir, 0755); err != nil {
				return fmt.Errorf("failed to create output directory: %w", err)
			}

			for _, file := range result.Files {
				outPath := filepath.Join(outputDir, file.Path)
				if err := os.WriteFile(outPath, []byte(file.Content), 0644); err != nil {
					return fmt.Errorf("failed to write %s: %w", outPath, err)
				}
				fmt.Printf("  Generated: %s\n", outPath)
			}

			fmt.Printf("\n✅ Generated %d files for %s framework\n", len(result.Files), framework)
			return nil
		},
	}

	cmd.Flags().StringVar(&framework, "framework", "", "Target framework: react, vue, or svelte (required)")
	cmd.Flags().StringVar(&inputDir, "dir", ".", "Directory containing primitive definitions")
	cmd.Flags().StringVar(&outputDir, "output", "./generated", "Output directory for generated components")
	cmd.MarkFlagRequired("framework")

	return cmd
}
