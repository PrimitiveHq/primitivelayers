package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/primitivelayers/primitivelayers/internal/depgraph"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func impactCmd() *cobra.Command {
	var (
		primDir string
		output  string
		export  string
	)

	cmd := &cobra.Command{
		Use:   "impact [primitive-id]",
		Short: "Analyze impact of changing a primitive",
		Long:  "Build a dependency graph and compute affected compositions, downstream consumers, and breaking-change severity.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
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

			graph := depgraph.BuildGraph(reg)

			// Export graph if requested
			if export != "" {
				return exportGraph(graph, export)
			}

			if len(args) == 0 {
				return printGraphSummary(graph, output)
			}

			primitiveID := args[0]
			impact := graph.Impact(primitiveID)

			switch output {
			case "json":
				data, _ := json.MarshalIndent(impact, "", "  ")
				fmt.Println(string(data))
			default:
				printImpactResult(impact)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&primDir, "dir", "src/primitives", "Directory containing primitive definitions")
	cmd.Flags().StringVar(&output, "output", "text", "Output format: text, json")
	cmd.Flags().StringVar(&export, "export", "", "Export graph: dot, html")

	return cmd
}

func printGraphSummary(graph *depgraph.Graph, output string) error {
	if output == "json" {
		data, _ := json.MarshalIndent(map[string]interface{}{
			"nodes":     len(graph.Nodes),
			"edges":     len(graph.Edges),
			"has_cycle": graph.HasCycle,
			"cycles":    graph.Cycles,
		}, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	fmt.Println("🔗 Primitive Dependency Graph")
	fmt.Printf("  Nodes: %d\n", len(graph.Nodes))
	fmt.Printf("  Edges: %d\n", len(graph.Edges))

	if graph.HasCycle {
		fmt.Printf("  ⚠ Cycles detected: %d\n", len(graph.Cycles))
		for _, cycle := range graph.Cycles {
			fmt.Printf("    → %s\n", fmt.Sprintf("%v", cycle))
		}
	} else {
		fmt.Println("  ✓ No cycles detected")
	}

	sorted, err := graph.TopologicalSort()
	if err == nil && len(sorted) > 0 {
		fmt.Println("\n  Topological order:")
		for i, id := range sorted {
			node := graph.Nodes[id]
			fmt.Printf("    %d. %s (kind: %s)\n", i+1, id, node.Kind)
		}
	}

	return nil
}

func printImpactResult(impact *depgraph.ImpactResult) {
	fmt.Printf("📊 Impact Analysis: %s\n", impact.PrimitiveID)
	fmt.Printf("  Severity: %s\n", impact.BreakingSeverity)
	fmt.Printf("  Affected: %d primitives\n", impact.AffectedCount)

	if len(impact.DirectDependents) > 0 {
		fmt.Println("\n  Direct dependents:")
		for _, d := range impact.DirectDependents {
			fmt.Printf("    → %s\n", d)
		}
	}

	if len(impact.TransitiveDeps) > 0 {
		fmt.Println("\n  Transitive dependents:")
		for _, d := range impact.TransitiveDeps {
			fmt.Printf("    ↳ %s\n", d)
		}
	}

	if len(impact.Recommendations) > 0 {
		fmt.Println("\n  Recommendations:")
		for _, r := range impact.Recommendations {
			fmt.Printf("    💡 %s\n", r)
		}
	}
}

func exportGraph(graph *depgraph.Graph, format string) error {
	switch format {
	case "dot":
		fmt.Print(graph.ExportDOT())
	case "html":
		fmt.Print(graph.ExportHTML())
	default:
		return fmt.Errorf("unsupported export format: %s (use 'dot' or 'html')", format)
	}
	return nil
}
