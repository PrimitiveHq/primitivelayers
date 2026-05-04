package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/primitivelayers/primitivelayers/internal/template"
	"github.com/spf13/cobra"
)

func createCmd() *cobra.Command {
	var (
		templateName string
		output       string
		jsonOutput   bool
		listAll      bool
		params       map[string]string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new composition from a template",
		Long:  "Create a new composition from a built-in or installed template with parameter resolution.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if listAll {
				templates := template.ListBuiltins()
				if jsonOutput {
					data, _ := json.MarshalIndent(templates, "", "  ")
					fmt.Println(string(data))
				} else {
					fmt.Println("Available templates:")
					for _, t := range templates {
						fmt.Printf("  📋 %-20s %s\n", t.Name, t.Description)
						if len(t.Tags) > 0 {
							fmt.Printf("     Tags: %v\n", t.Tags)
						}
					}
				}
				return nil
			}

			if templateName == "" {
				return fmt.Errorf("--template is required; use --list to see available templates")
			}

			// Try built-in first, then file
			var tmpl *template.Template
			var err error

			tmpl, err = template.GetBuiltin(templateName)
			if err != nil {
				tmpl, err = template.LoadFromFile(templateName)
				if err != nil {
					return fmt.Errorf("template %q not found: %w", templateName, err)
				}
			}

			if !jsonOutput {
				fmt.Printf("📋 Using template: %s (v%s)\n", tmpl.Name, tmpl.Version)
				if len(tmpl.Parameters) > 0 {
					fmt.Println("   Parameters:")
					for _, p := range tmpl.Parameters {
						req := ""
						if p.Required {
							req = " (required)"
						}
						fmt.Printf("     %s: %s [%s]%s\n", p.Name, p.Description, p.Type, req)
					}
				}
			}

			// Convert string params to interface{}
			paramValues := make(map[string]interface{})
			for k, v := range params {
				paramValues[k] = v
			}

			result, err := tmpl.Resolve(paramValues)
			if err != nil {
				return fmt.Errorf("failed to resolve template: %w", err)
			}

			if output != "" {
				if err := os.WriteFile(output, result, 0644); err != nil {
					return fmt.Errorf("failed to write output: %w", err)
				}
				fmt.Printf("✅ Composition written to: %s\n", output)
			} else {
				var pretty json.RawMessage
				if err := json.Unmarshal(result, &pretty); err == nil {
					formatted, _ := json.MarshalIndent(pretty, "", "  ")
					fmt.Println(string(formatted))
				} else {
					fmt.Println(string(result))
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&templateName, "template", "", "Template name or file path")
	cmd.Flags().StringVar(&output, "output", "", "Output file path")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	cmd.Flags().BoolVar(&listAll, "list", false, "List available templates")
	params = make(map[string]string)
	cmd.Flags().StringToStringVar(&params, "param", nil, "Template parameters (key=value)")

	return cmd
}

func templateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "template",
		Short: "Manage composition templates",
	}

	publishSubCmd := &cobra.Command{
		Use:   "publish <template-file>",
		Short: "Publish a template to the registry",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tmpl, err := template.LoadFromFile(args[0])
			if err != nil {
				return fmt.Errorf("failed to load template: %w", err)
			}
			fmt.Printf("📤 Publishing template: %s (v%s)\n", tmpl.Name, tmpl.Version)
			fmt.Println("   ℹ️  Publishing requires a running registry server")
			return nil
		},
	}

	installSubCmd := &cobra.Command{
		Use:   "install <template-name>",
		Short: "Install a template from the registry",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("📥 Installing template: %s\n", args[0])
			fmt.Println("   ℹ️  Installation requires a running registry server")
			return nil
		},
	}

	cmd.AddCommand(publishSubCmd)
	cmd.AddCommand(installSubCmd)

	return cmd
}
