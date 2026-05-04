package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/primitivelayers/primitivelayers/internal/abac"
	"github.com/spf13/cobra"
)

func policyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "policy",
		Short: "Manage composition access control policies",
	}

	cmd.AddCommand(policyTestCmd())
	cmd.AddCommand(policyListCmd())
	cmd.AddCommand(policyValidateCmd())

	return cmd
}

func policyTestCmd() *cobra.Command {
	var (
		policyDir string
		role      string
		team      string
		env       string
		action    string
		resource  string
	)

	cmd := &cobra.Command{
		Use:   "test",
		Short: "Dry-run policy evaluation",
		Long:  "Simulate an access request against loaded ABAC policies without recording to audit log.",
		RunE: func(cmd *cobra.Command, args []string) error {
			engine := abac.NewEngine()

			policies, err := loadPolicies(policyDir)
			if err != nil {
				return err
			}
			for _, p := range policies {
				engine.AddPolicy(p)
			}

			req := abac.AccessRequest{
				Subject: abac.SubjectAttributes{
					Role: role,
					Team: team,
					Env:  env,
				},
				Action: abac.Action(action),
				Resource: abac.ResourcePattern{
					Type:      "primitive",
					IDPattern: resource,
				},
			}

			decision := engine.Simulate(req)

			if decision.Allowed {
				fmt.Printf("✅ ALLOWED\n")
			} else {
				fmt.Printf("❌ DENIED\n")
			}
			fmt.Printf("  Reason: %s\n", decision.Reason)
			if decision.MatchedRule != "" {
				fmt.Printf("  Matched rule: %s (policy: %s)\n", decision.MatchedRule, decision.PolicyID)
			}
			fmt.Printf("  Eval time: %v\n", decision.EvalTime)

			return nil
		},
	}

	cmd.Flags().StringVar(&policyDir, "dir", ".", "Directory containing *.plpolicy.json files")
	cmd.Flags().StringVar(&role, "role", "", "Subject role")
	cmd.Flags().StringVar(&team, "team", "", "Subject team")
	cmd.Flags().StringVar(&env, "env", "", "Subject environment")
	cmd.Flags().StringVar(&action, "action", "compose", "Action: compose, validate, publish, read")
	cmd.Flags().StringVar(&resource, "resource", "*", "Resource ID pattern")

	return cmd
}

func policyListCmd() *cobra.Command {
	var policyDir string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List loaded ABAC policies",
		RunE: func(cmd *cobra.Command, args []string) error {
			policies, err := loadPolicies(policyDir)
			if err != nil {
				return err
			}

			if len(policies) == 0 {
				fmt.Println("No policies found.")
				return nil
			}

			fmt.Printf("📋 ABAC Policies (%d)\n", len(policies))
			for _, p := range policies {
				enabled := "✅"
				if !p.Enabled {
					enabled = "❌"
				}
				fmt.Printf("  %s %s (%d rules) - %s\n", enabled, p.ID, len(p.Rules), p.Name)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&policyDir, "dir", ".", "Directory containing *.plpolicy.json files")
	return cmd
}

func policyValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <file>",
		Short: "Validate a policy file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("failed to read file: %w", err)
			}

			p, err := abac.LoadPolicy(data)
			if err != nil {
				fmt.Printf("❌ Invalid policy: %v\n", err)
				return err
			}

			fmt.Printf("✅ Policy %q is valid (%d rules)\n", p.ID, len(p.Rules))
			return nil
		},
	}
}

func loadPolicies(dir string) ([]*abac.ABACPolicy, error) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.plpolicy.json"))
	var policies []*abac.ABACPolicy

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		p, err := abac.LoadPolicy(data)
		if err != nil {
			fmt.Printf("  ⚠ Skipping %s: %v\n", filepath.Base(file), err)
			continue
		}
		policies = append(policies, p)
	}

	return policies, nil
}

// unused import guard
var _ = json.Marshal
