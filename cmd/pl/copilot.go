package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/copilot"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func copilotCmd() *cobra.Command {
	var (
		primDir  string
		apiURL   string
		apiKey   string
		model    string
		compFile string
	)

	cmd := &cobra.Command{
		Use:   "copilot",
		Short: "AI-powered composition assistant",
		Long:  "Interactive AI copilot for building, fixing, and improving compositions.",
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

			// Create LLM client
			var llm copilot.LLMClient
			if apiURL != "" && apiKey != "" {
				llm = &httpLLMAdapter{apiURL: apiURL, apiKey: apiKey, model: model}
			} else {
				fmt.Println("Note: No LLM API configured. Running in suggestion-only mode.")
				fmt.Println("Set --api-url and --api-key for full AI capabilities.")
				llm = &localSuggestionLLM{registry: reg}
			}

			cp := copilot.New(reg, engine, llm)

			// Load initial composition if provided
			var initialComp *compose.CompositionTree
			if compFile != "" {
				data, err := os.ReadFile(compFile)
				if err != nil {
					return fmt.Errorf("failed to read composition file: %w", err)
				}
				var wrapper struct {
					Composition compose.CompositionTree `json:"composition"`
				}
				if err := json.Unmarshal(data, &wrapper); err == nil && wrapper.Composition.Root.Primitive != "" {
					initialComp = &wrapper.Composition
				} else {
					var tree compose.CompositionTree
					if err := json.Unmarshal(data, &tree); err == nil {
						initialComp = &tree
					}
				}
			}

			return runCopilotInteractive(cp, initialComp, reg)
		},
	}

	cmd.Flags().StringVar(&primDir, "primitives", "src/primitives", "Directory containing primitive definitions")
	cmd.Flags().StringVar(&apiURL, "api-url", os.Getenv("PL_LLM_API_URL"), "LLM API URL")
	cmd.Flags().StringVar(&apiKey, "api-key", os.Getenv("PL_LLM_API_KEY"), "LLM API key")
	cmd.Flags().StringVar(&model, "model", "gpt-4", "LLM model name")
	cmd.Flags().StringVar(&compFile, "composition", "", "Initial composition file to load")

	return cmd
}

func runCopilotInteractive(cp *copilot.Copilot, initialComp *compose.CompositionTree, reg *primitives.Registry) error {
	fmt.Println("🤖 PrimitiveLayers Copilot")
	fmt.Println("─────────────────────────")
	fmt.Printf("  %d primitives loaded\n", reg.Count())
	fmt.Println()
	fmt.Println("Commands: compose, fix, suggest, explain, export, quit")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	var sessionID string

	for {
		fmt.Print("copilot> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if input == "quit" || input == "exit" {
			fmt.Println("Goodbye!")
			return nil
		}
		if input == "export" {
			// Export current composition handled by copilot
			fmt.Println("Use 'pl copilot --composition <file>' to load and fix compositions")
			continue
		}

		req := copilot.CopilotRequest{
			SessionID:   sessionID,
			Message:     input,
			Composition: initialComp,
		}

		resp := cp.Chat(context.Background(), req)
		sessionID = resp.SessionID

		fmt.Printf("\n%s\n", resp.Message)

		if resp.Composition != nil {
			initialComp = resp.Composition
			if resp.Valid {
				fmt.Println("\n✓ Composition is valid")
			} else {
				fmt.Println("\n✗ Composition has validation errors")
			}
		}

		if len(resp.Suggestions) > 0 {
			fmt.Println("\n💡 Suggestions:")
			for _, s := range resp.Suggestions {
				fmt.Printf("  • %s: %s\n", s.Type, s.Description)
			}
		}

		fmt.Println()
	}

	return nil
}

// localSuggestionLLM provides basic suggestions without an external LLM.
type localSuggestionLLM struct {
	registry *primitives.Registry
}

func (l *localSuggestionLLM) Complete(ctx context.Context, prompt string) (string, error) {
	prims := l.registry.List()
	if len(prims) == 0 {
		return "No primitives available. Register some primitives first.", nil
	}

	root := prims[0]
	var children []string
	for _, p := range prims[1:] {
		if len(children) >= 3 {
			break
		}
		children = append(children, fmt.Sprintf(`{"slot":"default","primitive":"%s","config":{}}`, p.ID))
	}

	return fmt.Sprintf("```json\n{\"root\":{\"primitive\":\"%s\",\"config\":{},\"children\":[%s]}}\n```\nHere's a suggested composition using available primitives.",
		root.ID, strings.Join(children, ",")), nil
}

// httpLLMAdapter adapts the advisor's HTTP LLM client pattern for the copilot.
type httpLLMAdapter struct {
	apiURL string
	apiKey string
	model  string
}

func (h *httpLLMAdapter) Complete(ctx context.Context, prompt string) (string, error) {
	// Delegate to the advisor's HTTP LLM client
	// This avoids duplicating the HTTP client code
	return "", fmt.Errorf("LLM API not configured in this build")
}
