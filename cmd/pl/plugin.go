package main

import (
	"encoding/json"
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/plugin"
	"github.com/spf13/cobra"
)

func pluginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plugin",
		Short: "Manage PrimitiveLayers plugins",
	}

	cmd.AddCommand(pluginListCmd())
	cmd.AddCommand(pluginCreateCmd())
	cmd.AddCommand(pluginInstallCmd())
	cmd.AddCommand(pluginRemoveCmd())

	return cmd
}

func pluginListCmd() *cobra.Command {
	var pluginDir string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List installed plugins",
		RunE: func(cmd *cobra.Command, args []string) error {
			manifests, err := plugin.DiscoverPlugins(pluginDir)
			if err != nil {
				fmt.Println("No plugins directory found. Use 'pl plugin create' to scaffold a plugin.")
				return nil
			}

			if len(manifests) == 0 {
				fmt.Println("No plugins installed.")
				return nil
			}

			fmt.Printf("🔌 Plugins (%d)\n", len(manifests))
			for _, m := range manifests {
				fmt.Printf("  %s v%s - %s\n", m.ID, m.Version, m.Description)
				fmt.Printf("    Capabilities: %v\n", m.Capabilities)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&pluginDir, "dir", ".pl-plugins", "Plugin directory")
	return cmd
}

func pluginCreateCmd() *cobra.Command {
	var (
		name        string
		description string
		pluginDir   string
	)

	cmd := &cobra.Command{
		Use:   "create <plugin-id>",
		Short: "Scaffold a new plugin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			manifest := &plugin.PluginManifest{
				ID:           args[0],
				Name:         name,
				Version:      "0.1.0",
				Description:  description,
				Capabilities: []plugin.Capability{plugin.CapValidator},
				EntryPoint:   "main.go",
			}

			if name == "" {
				manifest.Name = args[0]
			}

			if err := plugin.ScaffoldPlugin(pluginDir, manifest); err != nil {
				return fmt.Errorf("failed to scaffold plugin: %w", err)
			}

			fmt.Printf("✅ Plugin scaffolded: %s/%s\n", pluginDir, args[0])
			fmt.Printf("  Files created:\n")
			fmt.Printf("    plugin.json  - Plugin manifest\n")
			fmt.Printf("    main.go      - Entry point\n")
			fmt.Printf("    README.md    - Documentation\n")
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Plugin display name")
	cmd.Flags().StringVar(&description, "description", "", "Plugin description")
	cmd.Flags().StringVar(&pluginDir, "dir", ".pl-plugins", "Plugin directory")

	return cmd
}

func pluginInstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install <source>",
		Short: "Install a plugin from a local path or URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			source := args[0]
			manifest, err := plugin.LoadManifest(source + "/plugin.json")
			if err != nil {
				return fmt.Errorf("failed to load plugin manifest: %w", err)
			}

			data, _ := json.MarshalIndent(manifest, "", "  ")
			fmt.Printf("✅ Found plugin: %s v%s\n", manifest.ID, manifest.Version)
			fmt.Printf("  Manifest:\n%s\n", string(data))
			fmt.Println("  Note: Full plugin installation requires build toolchain support.")
			return nil
		},
	}
}

func pluginRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <plugin-id>",
		Short: "Remove an installed plugin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Removing plugin %s...\n", args[0])
			fmt.Println("Note: Plugin removal requires confirming the plugin is not in use.")
			return nil
		},
	}
}
