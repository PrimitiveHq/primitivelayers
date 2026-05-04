package main

import (
	"encoding/json"
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/promotion"
	"github.com/spf13/cobra"
)

func promoteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "promote",
		Short: "Manage multi-environment composition promotion",
	}

	cmd.AddCommand(promoteCompCmd())
	cmd.AddCommand(promoteRollbackCmd())
	cmd.AddCommand(promoteHistoryCmd())
	cmd.AddCommand(promoteEnvsCmd())

	return cmd
}

func promoteCompCmd() *cobra.Command {
	var (
		targetEnv string
		approver  string
		approve   bool
		configFile string
	)

	cmd := &cobra.Command{
		Use:   "run <composition-id>",
		Short: "Promote a composition to a target environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			engine := promotion.NewEngine()

			if configFile != "" {
				config, err := promotion.LoadConfig(configFile)
				if err != nil {
					return fmt.Errorf("failed to load config: %w", err)
				}
				engine.Configure(config)
			} else {
				// Default environments
				engine.Configure(&promotion.EnvironmentConfig{
					Environments: []promotion.Environment{
						{Name: promotion.EnvDev, Description: "Development"},
						{Name: promotion.EnvStaging, Description: "Staging"},
						{Name: promotion.EnvProd, Description: "Production", RequiresApproval: true},
					},
					PromotionOrder: []promotion.EnvironmentName{
						promotion.EnvDev, promotion.EnvStaging, promotion.EnvProd,
					},
				})
			}

			result := engine.Promote(promotion.PromotionRequest{
				CompositionID: args[0],
				TargetEnv:     promotion.EnvironmentName(targetEnv),
				Approver:      approver,
				Approved:      approve,
			})

			if result.Success {
				fmt.Printf("✅ Promoted %s: %s → %s\n", args[0], result.FromEnv, result.ToEnv)
			} else {
				fmt.Printf("❌ Promotion failed: %s\n", result.Error)
			}

			if len(result.Checks) > 0 {
				fmt.Println("\n  Pre-promotion checks:")
				for _, c := range result.Checks {
					icon := "✅"
					if !c.Passed {
						icon = "❌"
					}
					fmt.Printf("    %s %s: %s\n", icon, c.RuleID, c.Message)
				}
			}

			if !result.Success {
				return fmt.Errorf("promotion failed")
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&targetEnv, "to", "staging", "Target environment: dev, staging, production")
	cmd.Flags().StringVar(&approver, "approver", "", "Approver identity")
	cmd.Flags().BoolVar(&approve, "approve", false, "Approve the promotion")
	cmd.Flags().StringVar(&configFile, "config", "", "Environment config file (*.plenv.json)")

	return cmd
}

func promoteRollbackCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rollback <composition-id>",
		Short: "Rollback a composition to its previous environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			engine := promotion.NewEngine()
			// In production, would load state from persistent storage

			result := engine.Rollback(args[0])
			if result.Success {
				fmt.Printf("✅ Rolled back %s: %s → %s\n", args[0], result.FromEnv, result.ToEnv)
			} else {
				fmt.Printf("❌ Rollback failed: %s\n", result.Error)
			}
			return nil
		},
	}
}

func promoteHistoryCmd() *cobra.Command {
	var (
		compID string
		limit  int
		output string
	)

	cmd := &cobra.Command{
		Use:   "history",
		Short: "Show promotion history",
		RunE: func(cmd *cobra.Command, args []string) error {
			engine := promotion.NewEngine()
			// In production, would load history from persistent storage

			history := engine.History(compID, limit)
			if len(history) == 0 {
				fmt.Println("No promotion history found.")
				return nil
			}

			if output == "json" {
				data, _ := json.MarshalIndent(history, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("📋 Promotion History (%d entries)\n", len(history))
			for _, h := range history {
				fmt.Printf("  %s  %s  %s → %s  by %s  [%s]\n",
					h.Timestamp.Format("2006-01-02 15:04"),
					h.CompositionID, h.FromEnv, h.ToEnv,
					h.Approver, h.Status)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&compID, "id", "", "Filter by composition ID")
	cmd.Flags().IntVar(&limit, "limit", 20, "Max entries to show")
	cmd.Flags().StringVar(&output, "output", "text", "Output format: text, json")

	return cmd
}

func promoteEnvsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "envs",
		Short: "List configured environments",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("🌍 Default Environments:")
			fmt.Println("  dev        → Development (no restrictions)")
			fmt.Println("  staging    → Staging (pre-promotion checks)")
			fmt.Println("  production → Production (requires approval)")
			fmt.Println("\n  Configure custom environments in *.plenv.json")
			return nil
		},
	}
}
