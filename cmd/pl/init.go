package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func initCmd() *cobra.Command {
	var (
		template string
		sdk      string
		noGit    bool
	)

	cmd := &cobra.Command{
		Use:   "init [project-name]",
		Short: "Initialize a new PrimitiveLayers project",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := "my-primitives"
			if len(args) > 0 {
				projectName = args[0]
			}

			return runInit(projectName, template, sdk, noGit)
		},
	}

	cmd.Flags().StringVar(&template, "template", "basic", "Project template (basic, dashboard)")
	cmd.Flags().StringVar(&sdk, "sdk", "typescript", "SDK language (typescript, go)")
	cmd.Flags().BoolVar(&noGit, "no-git", false, "Skip git initialization")

	return cmd
}

func runInit(name, template, sdk string, noGit bool) error {
	// Sanitize project name to prevent path traversal
	if strings.Contains(name, "..") || filepath.IsAbs(name) {
		return fmt.Errorf("invalid project name %q: must be a relative path without '..'", name)
	}

	// Create project directory
	if err := os.MkdirAll(name, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Create directory structure
	dirs := []string{
		"src/primitives",
		"src/tests/compositions",
		"schemas",
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(name, dir), 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Create pl.config.json
	config := map[string]interface{}{
		"name":    name,
		"version": "0.1.0",
		"primitives": map[string]interface{}{
			"include": []string{"src/primitives/**/*.json"},
		},
		"validation": map[string]interface{}{
			"strict":               true,
			"require_descriptions": true,
		},
		"serve": map[string]interface{}{
			"port": 4200,
		},
	}

	configBytes, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	if err := os.WriteFile(filepath.Join(name, "pl.config.json"), configBytes, 0644); err != nil {
		return err
	}

	// Create example primitive based on template
	var examplePrimitive map[string]interface{}
	switch template {
	case "dashboard":
		examplePrimitive = createDashboardExample()
	default:
		examplePrimitive = createBasicExample()
	}

	primBytes, err := json.MarshalIndent(examplePrimitive, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal example primitive: %w", err)
	}
	if err := os.WriteFile(filepath.Join(name, "src/primitives/example.json"), primBytes, 0644); err != nil {
		return err
	}

	// Create README
	readme := fmt.Sprintf("# %s\n\nA PrimitiveLayers project.\n\n## Getting Started\n\n```bash\npl validate\npl serve\n```\n\n## Project Structure\n\n```\n%s/\n├── pl.config.json          # PrimitiveLayers configuration\n├── src/\n│   ├── primitives/         # Primitive definitions\n│   └── tests/\n│       └── compositions/   # Composition tests\n└── schemas/                # Generated schemas\n```\n", name, name)
	if err := os.WriteFile(filepath.Join(name, "README.md"), []byte(readme), 0644); err != nil {
		return err
	}

	fmt.Printf("✓ Created PrimitiveLayers project %q\n", name)
	fmt.Printf("  Template: %s\n", template)
	fmt.Printf("  SDK: %s\n\n", sdk)
	fmt.Printf("  Next steps:\n")
	fmt.Printf("    cd %s\n", name)
	fmt.Printf("    pl validate\n")
	fmt.Printf("    pl serve\n")

	return nil
}

func createBasicExample() map[string]interface{} {
	return map[string]interface{}{
		"id":      "example-widget",
		"version": "1.0.0",
		"kind":    "ui",
		"intent": map[string]interface{}{
			"primary":     "display-example",
			"description": "An example primitive widget",
			"categories":  []string{"example"},
		},
		"schema": map[string]interface{}{
			"config": map[string]interface{}{
				"type":     "object",
				"required": []string{"title"},
				"properties": map[string]interface{}{
					"title": map[string]interface{}{
						"type":        "string",
						"description": "Widget title",
					},
				},
			},
		},
		"constraints": map[string]interface{}{
			"allowed_in": []string{"layout-*"},
		},
		"metadata": map[string]interface{}{
			"display_name": "Example Widget",
			"author":       "PrimitiveLayers",
			"license":      "MIT",
		},
	}
}

func createDashboardExample() map[string]interface{} {
	return map[string]interface{}{
		"id":      "metric-card",
		"version": "1.0.0",
		"kind":    "ui",
		"intent": map[string]interface{}{
			"primary":      "display-single-metric",
			"description":  "Displays a single numeric metric with optional trend indicator",
			"categories":   []string{"visualization", "metrics", "dashboard"},
			"capabilities": []string{"render-metric", "show-trend"},
		},
		"schema": map[string]interface{}{
			"config": map[string]interface{}{
				"type":     "object",
				"required": []string{"metric"},
				"properties": map[string]interface{}{
					"metric": map[string]interface{}{
						"type":        "string",
						"description": "The metric identifier to display",
					},
					"label": map[string]interface{}{
						"type":        "string",
						"description": "Display label for the metric",
					},
					"format": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"number", "currency", "percentage"},
						"default":     "number",
						"description": "How to format the metric value",
					},
					"show_trend": map[string]interface{}{
						"type":    "boolean",
						"default": false,
					},
				},
			},
		},
		"constraints": map[string]interface{}{
			"allowed_in":    []string{"layout-*", "dashboard-*"},
			"max_instances": 20,
		},
		"metadata": map[string]interface{}{
			"display_name": "Metric Card",
			"tags":         []string{"dashboard", "metrics", "kpi"},
			"author":       "PrimitiveLayers Core",
			"license":      "MIT",
		},
	}
}
