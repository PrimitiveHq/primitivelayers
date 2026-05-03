package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func validateCmd() *cobra.Command {
	var (
		composition string
		strict      bool
		jsonOutput  bool
		dir         string
	)

	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate primitive definitions and compositions",
		RunE: func(cmd *cobra.Command, args []string) error {
			if composition != "" {
				return validateComposition(composition, dir, strict, jsonOutput)
			}
			return validatePrimitives(dir, strict, jsonOutput)
		},
	}

	cmd.Flags().StringVar(&composition, "composition", "", "Validate a specific composition file")
	cmd.Flags().BoolVar(&strict, "strict", false, "Treat warnings as errors")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	cmd.Flags().StringVar(&dir, "dir", "src/primitives", "Directory containing primitive JSON files")

	return cmd
}

func validatePrimitives(dir string, strict, jsonOutput bool) error {
	// Find primitive files
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return err
	}

	if verbose {
		log.Printf("Searching for primitives in %s/*.json: found %d files", dir, len(files))
	}

	if len(files) == 0 {
		// Also check current directory
		files, err = filepath.Glob("*.json")
		if err != nil {
			log.Printf("Warning: glob pattern error for *.json: %s", err)
		}
		if verbose {
			log.Printf("Fallback: searching for primitives in *.json: found %d files", len(files))
		}
		if len(files) == 0 {
			fmt.Println("No primitive definition files found.")
			fmt.Println("Run 'pl init' to create a new project, or ensure you're in a PrimitiveLayers project directory.")
			return nil
		}
	}

	var results []map[string]interface{}
	totalValid := 0
	totalInvalid := 0

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "✗ %s — could not read file: %s\n", file, err)
			totalInvalid++
			continue
		}

		var p primitives.Primitive
		if err := json.Unmarshal(data, &p); err != nil {
			if jsonOutput {
				results = append(results, map[string]interface{}{
					"file":  file,
					"valid": false,
					"errors": []map[string]interface{}{
						{"code": "PARSE_ERROR", "message": err.Error()},
					},
				})
			} else {
				fmt.Fprintf(os.Stderr, "✗ %s — parse error: %s\n", file, err)
			}
			totalInvalid++
			continue
		}

		errs := p.Validate()
		if len(errs) > 0 {
			if jsonOutput {
				results = append(results, map[string]interface{}{
					"file":   file,
					"valid":  false,
					"errors": errs,
				})
			} else {
				fmt.Fprintf(os.Stderr, "✗ %s (%s v%s)\n", file, p.ID, p.Version)
				for _, e := range errs {
					fmt.Fprintf(os.Stderr, "  ERROR [%s]: %s\n", e.Code, e.Message)
				}
			}
			totalInvalid++
		} else {
			if jsonOutput {
				results = append(results, map[string]interface{}{
					"file":    file,
					"valid":   true,
					"id":      p.ID,
					"version": p.Version,
				})
			} else {
				fmt.Printf("✓ %s (%s v%s) — valid\n", file, p.ID, p.Version)
			}
			totalValid++
		}
	}

	if jsonOutput {
		output, err := json.MarshalIndent(map[string]interface{}{
			"results": results,
			"summary": map[string]interface{}{
				"total":   totalValid + totalInvalid,
				"valid":   totalValid,
				"invalid": totalInvalid,
			},
		}, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON output: %w", err)
		}
		fmt.Println(string(output))
	} else {
		fmt.Printf("\n%d of %d primitives valid.\n", totalValid, totalValid+totalInvalid)
	}

	if totalInvalid > 0 {
		return fmt.Errorf("%d primitive(s) invalid", totalInvalid)
	}

	return nil
}

func validateComposition(file string, dir string, strict, jsonOutput bool) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("could not read composition file: %w", err)
	}

	// Load primitives from --dir to build the registry
	registry := primitives.NewRegistry()
	primFiles, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return fmt.Errorf("invalid glob pattern for primitives directory %q: %w", dir, err)
	}
	for _, pf := range primFiles {
		pdata, err := os.ReadFile(pf)
		if err != nil {
			continue
		}
		var p primitives.Primitive
		if err := json.Unmarshal(pdata, &p); err != nil {
			continue
		}
		if errs := p.Validate(); len(errs) == 0 {
			registry.Register(&p)
		}
	}

	// Parse composition into a ValidateRequest
	var req compose.ValidateRequest
	if err := json.Unmarshal(data, &req); err != nil {
		// Fall back to basic structure check
		var raw map[string]interface{}
		if jsonErr := json.Unmarshal(data, &raw); jsonErr != nil {
			return fmt.Errorf("invalid JSON in composition file: %w", err)
		}
		if _, ok := raw["root"]; !ok {
			if jsonOutput {
				output, _ := json.MarshalIndent(map[string]interface{}{
					"valid": false,
					"errors": []map[string]interface{}{
						{"code": "MISSING_ROOT", "message": "Composition must have a 'root' field"},
					},
				}, "", "  ")
				fmt.Println(string(output))
			} else {
				fmt.Println("✗ Composition is missing required 'root' field")
			}
			return fmt.Errorf("composition validation failed")
		}
		return fmt.Errorf("could not parse composition: %w", err)
	}

	// Run the composition engine validation
	engine := compose.NewEngine(registry)
	if strict {
		req.Options = &compose.ValidateOptions{Strict: true}
	}
	resp := engine.Validate(context.Background(), req)

	if jsonOutput {
		output, err := json.MarshalIndent(resp, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON output: %w", err)
		}
		fmt.Println(string(output))
	} else {
		if resp.Valid {
			fmt.Printf("✓ Composition %s — valid\n", file)
		} else {
			fmt.Printf("✗ Composition %s — validation failed\n", file)
			for _, e := range resp.Errors {
				fmt.Fprintf(os.Stderr, "  ERROR [%s]: %s\n", e.Code, e.Message)
				if e.Suggestion != "" {
					fmt.Fprintf(os.Stderr, "    Suggestion: %s\n", e.Suggestion)
				}
			}
		}
		for _, w := range resp.Warnings {
			fmt.Fprintf(os.Stderr, "  WARN [%s]: %s\n", w.Code, w.Message)
		}
	}

	if !resp.Valid {
		return fmt.Errorf("composition validation failed")
	}

	return nil
}
