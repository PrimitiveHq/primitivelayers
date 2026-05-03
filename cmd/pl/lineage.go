package main

import (
	"encoding/json"
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/lineage"
	"github.com/spf13/cobra"
)

func lineageCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lineage",
		Short: "Track composition lineage and provenance",
	}

	cmd.AddCommand(lineageShowCmd())
	cmd.AddCommand(lineageExportCmd())
	cmd.AddCommand(lineageListCmd())

	return cmd
}

func lineageShowCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "show <composition-id>",
		Short: "Show lineage chain for a composition",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store := lineage.NewStore()
			// In production, this would load from persistent storage
			chain, err := store.GetChain(args[0])
			if err != nil {
				return fmt.Errorf("no lineage data found for %s (lineage tracking must be enabled)", args[0])
			}

			if output == "json" {
				data, _ := json.MarshalIndent(chain, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("📜 Lineage: %s\n", chain.CompositionID)
			fmt.Printf("  Created: %s\n", chain.CreatedAt.Format("2006-01-02 15:04:05"))
			fmt.Printf("  Last activity: %s\n", chain.LastActivity.Format("2006-01-02 15:04:05"))
			fmt.Printf("  Records: %d\n\n", len(chain.Records))

			for i, r := range chain.Records {
				fmt.Printf("  %d. [%s] %s by %s (%s)\n",
					i+1, r.Timestamp.Format("15:04:05"), r.Activity, r.Agent.Name, r.Agent.Type)
				if len(r.AppliedPolicies) > 0 {
					fmt.Printf("     Policies: %v\n", r.AppliedPolicies)
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&output, "output", "text", "Output format: text, json")
	return cmd
}

func lineageExportCmd() *cobra.Command {
	var format string

	cmd := &cobra.Command{
		Use:   "export <composition-id>",
		Short: "Export lineage in standard format",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store := lineage.NewStore()
			chain, err := store.GetChain(args[0])
			if err != nil {
				return fmt.Errorf("no lineage data found for %s", args[0])
			}

			var data []byte
			switch format {
			case "prov-o", "prov-jsonld":
				data, err = lineage.ExportPROVO(chain)
			case "prov-json":
				data, err = lineage.ExportProvJSON(chain)
			default:
				return fmt.Errorf("unsupported format: %s (use prov-o or prov-json)", format)
			}

			if err != nil {
				return fmt.Errorf("export failed: %w", err)
			}
			fmt.Println(string(data))
			return nil
		},
	}

	cmd.Flags().StringVar(&format, "format", "prov-json", "Export format: prov-json, prov-o")
	return cmd
}

func lineageListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List compositions with lineage data",
		RunE: func(cmd *cobra.Command, args []string) error {
			store := lineage.NewStore()
			ids := store.ListCompositions()

			if len(ids) == 0 {
				fmt.Println("No lineage data found. Enable lineage tracking to record composition provenance.")
				return nil
			}

			for _, id := range ids {
				chain, _ := store.GetChain(id)
				fmt.Printf("  %s (%d records, last: %s)\n",
					id, len(chain.Records), chain.LastActivity.Format("2006-01-02"))
			}
			return nil
		},
	}
}
