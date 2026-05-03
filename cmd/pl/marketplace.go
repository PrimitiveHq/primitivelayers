package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/primitivelayers/primitivelayers/internal/marketplace"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func publishCmd() *cobra.Command {
	var (
		namespace   string
		name        string
		version     string
		dir         string
		description string
		visibility  string
		tags        string
		author      string
		license     string
	)

	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Publish primitives to the marketplace",
		Long:  "Package and publish primitive definitions to the public or private registry.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if namespace == "" || name == "" || version == "" {
				return fmt.Errorf("--namespace, --name, and --version are required")
			}

			files, err := filepath.Glob(filepath.Join(dir, "*.json"))
			if err != nil {
				return fmt.Errorf("failed to glob primitives: %w", err)
			}
			if len(files) == 0 {
				return fmt.Errorf("no primitive JSON files found in %s", dir)
			}

			var prims []*primitives.Primitive
			for _, file := range files {
				data, err := os.ReadFile(file)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Warning: could not read %s: %s\n", file, err)
					continue
				}
				var p primitives.Primitive
				if err := json.Unmarshal(data, &p); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: could not parse %s: %s\n", file, err)
					continue
				}
				if errs := p.Validate(); len(errs) > 0 {
					fmt.Fprintf(os.Stderr, "Warning: %s has validation errors, skipping\n", file)
					continue
				}
				prims = append(prims, &p)
			}

			if len(prims) == 0 {
				return fmt.Errorf("no valid primitives found")
			}

			vis := marketplace.VisibilityPublic
			if visibility == "private" {
				vis = marketplace.VisibilityPrivate
			}

			pkg := &marketplace.Package{
				Name:        name,
				Namespace:   namespace,
				Version:     version,
				Description: description,
				Primitives:  prims,
				Visibility:  vis,
				Author:      author,
				License:     license,
			}
			if tags != "" {
				pkg.Tags = strings.Split(tags, ",")
			}

			// Serialize package manifest
			data, _ := json.MarshalIndent(pkg, "", "  ")
			outputFile := fmt.Sprintf("%s-%s-%s.plpkg.json", namespace, name, version)
			if err := os.WriteFile(outputFile, data, 0644); err != nil {
				return fmt.Errorf("failed to write package: %w", err)
			}

			fmt.Printf("✓ Package %s/%s@%s created (%d primitives)\n", namespace, name, version, len(prims))
			fmt.Printf("  → %s\n", outputFile)
			fmt.Println("\nTo publish to a remote registry, use:")
			fmt.Printf("  pl publish --registry <url> --file %s\n", outputFile)

			return nil
		},
	}

	cmd.Flags().StringVar(&namespace, "namespace", "", "Organization namespace (required)")
	cmd.Flags().StringVar(&name, "name", "", "Package name (required)")
	cmd.Flags().StringVar(&version, "version", "", "Package version (required, semver)")
	cmd.Flags().StringVar(&dir, "dir", "src/primitives", "Directory containing primitive JSON files")
	cmd.Flags().StringVar(&description, "description", "", "Package description")
	cmd.Flags().StringVar(&visibility, "visibility", "public", "Package visibility (public/private)")
	cmd.Flags().StringVar(&tags, "tags", "", "Comma-separated tags")
	cmd.Flags().StringVar(&author, "author", "", "Package author")
	cmd.Flags().StringVar(&license, "license", "MIT", "Package license")

	return cmd
}

func installCmd() *cobra.Command {
	var (
		version string
		dir     string
	)

	cmd := &cobra.Command{
		Use:   "install [namespace/name]",
		Short: "Install primitives from the marketplace",
		Long:  "Download and install primitive packages from the registry.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fullName := args[0]
			parts := strings.SplitN(fullName, "/", 2)
			if len(parts) != 2 {
				return fmt.Errorf("package name must be in format namespace/name")
			}

			// Look for local .plpkg.json file
			pattern := fmt.Sprintf("%s-*-%s*.plpkg.json", parts[0], parts[1])
			matches, _ := filepath.Glob(pattern)
			if len(matches) == 0 {
				fmt.Printf("Package %s not found locally.\n", fullName)
				fmt.Println("Remote registry install is not yet configured.")
				fmt.Println("To install from a local package file:")
				fmt.Printf("  pl install %s --file <path-to-plpkg.json>\n", fullName)
				return nil
			}

			data, err := os.ReadFile(matches[0])
			if err != nil {
				return fmt.Errorf("failed to read package file: %w", err)
			}

			var pkg marketplace.Package
			if err := json.Unmarshal(data, &pkg); err != nil {
				return fmt.Errorf("failed to parse package: %w", err)
			}

			// Create target directory
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("failed to create directory: %w", err)
			}

			installed := 0
			for _, p := range pkg.Primitives {
				primData, _ := json.MarshalIndent(p, "", "  ")
				outFile := filepath.Join(dir, p.ID+".json")
				if err := os.WriteFile(outFile, primData, 0644); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: could not write %s: %s\n", outFile, err)
					continue
				}
				installed++
			}

			fmt.Printf("✓ Installed %d primitives from %s@%s\n", installed, fullName, pkg.Version)
			fmt.Printf("  → %s/\n", dir)

			return nil
		},
	}

	cmd.Flags().StringVar(&version, "version", "latest", "Package version")
	cmd.Flags().StringVar(&dir, "dir", "src/primitives", "Target directory for primitive files")

	return cmd
}

func searchCmd() *cobra.Command {
	var (
		tags  string
		limit int
	)

	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Search the primitive marketplace",
		Long:  "Search for published primitive packages by keyword, tag, or category.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := ""
			if len(args) > 0 {
				query = args[0]
			}

			// Search local .plpkg.json files
			matches, _ := filepath.Glob("*.plpkg.json")
			if len(matches) == 0 {
				fmt.Println("No local packages found. Remote registry search is not yet configured.")
				return nil
			}

			catalog := marketplace.NewCatalog()
			for _, file := range matches {
				data, err := os.ReadFile(file)
				if err != nil {
					continue
				}
				var pkg marketplace.Package
				if err := json.Unmarshal(data, &pkg); err != nil {
					continue
				}
				catalog.Publish(&pkg)
			}

			var tagList []string
			if tags != "" {
				tagList = strings.Split(tags, ",")
			}

			results := catalog.Search(query, tagList, limit)
			if len(results) == 0 {
				fmt.Println("No packages found.")
				return nil
			}

			for _, r := range results {
				p := r.Package
				fmt.Printf("  %s/%s@%s", p.Namespace, p.Name, p.Version)
				if p.Description != "" {
					fmt.Printf(" — %s", p.Description)
				}
				fmt.Printf(" (%d primitives, %d downloads)\n", len(p.Primitives), p.Downloads)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&tags, "tags", "", "Filter by tags (comma-separated)")
	cmd.Flags().IntVar(&limit, "limit", 20, "Maximum results")

	return cmd
}
