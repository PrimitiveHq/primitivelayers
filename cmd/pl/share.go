package main

import (
	"encoding/json"
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/tenant"
	"github.com/spf13/cobra"
)

func shareCmd() *cobra.Command {
	var (
		sourceTenant string
		targetTenant string
		namespace    string
		permissions  []string
		jsonOutput   bool
	)

	cmd := &cobra.Command{
		Use:   "share",
		Short: "Manage cross-tenant sharing policies",
	}

	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a cross-tenant sharing policy",
		RunE: func(cmd *cobra.Command, args []string) error {
			if sourceTenant == "" || targetTenant == "" {
				return fmt.Errorf("--source and --target are required")
			}
			if len(permissions) == 0 {
				permissions = []string{"read"}
			}

			policy := tenant.SharePolicy{
				SourceTenant: sourceTenant,
				TargetTenant: targetTenant,
				Namespace:    namespace,
				Permissions:  permissions,
			}

			if jsonOutput {
				data, _ := json.MarshalIndent(policy, "", "  ")
				fmt.Println(string(data))
			} else {
				fmt.Printf("📤 Share policy created:\n")
				fmt.Printf("  Source: %s\n", sourceTenant)
				fmt.Printf("  Target: %s\n", targetTenant)
				if namespace != "" {
					fmt.Printf("  Namespace: %s\n", namespace)
				}
				fmt.Printf("  Permissions: %v\n", permissions)
			}

			return nil
		},
	}

	createCmd.Flags().StringVar(&sourceTenant, "source", "", "Source tenant ID (required)")
	createCmd.Flags().StringVar(&targetTenant, "target", "", "Target tenant ID (required)")
	createCmd.Flags().StringVar(&namespace, "namespace", "", "Restrict to specific namespace")
	createCmd.Flags().StringSliceVar(&permissions, "permissions", nil, "Permissions: read, use, fork")
	createCmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")

	cmd.AddCommand(createCmd)

	return cmd
}
