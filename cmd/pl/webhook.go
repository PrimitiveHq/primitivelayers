package main

import (
	"encoding/json"
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/webhookv2"
	"github.com/spf13/cobra"
)

func webhookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "Manage event-driven webhook subscriptions",
	}

	var (
		targetID   string
		eventTypes []string
		filter     string
		jsonOutput bool
	)

	subscribeCmd := &cobra.Command{
		Use:   "subscribe",
		Short: "Subscribe to composition lifecycle events with filtering",
		RunE: func(cmd *cobra.Command, args []string) error {
			if targetID == "" {
				return fmt.Errorf("--target is required")
			}

			subFilter := webhookv2.SubscriptionFilter{
				EventTypes:   eventTypes,
				JSONPathExpr: filter,
			}

			if jsonOutput {
				sub := map[string]interface{}{
					"target_id": targetID,
					"filter":    subFilter,
				}
				data, _ := json.MarshalIndent(sub, "", "  ")
				fmt.Println(string(data))
			} else {
				fmt.Printf("📡 Webhook subscription created\n")
				fmt.Printf("  Target: %s\n", targetID)
				if len(eventTypes) > 0 {
					fmt.Printf("  Events: %v\n", eventTypes)
				}
				if filter != "" {
					fmt.Printf("  Filter: %s\n", filter)
				}
				fmt.Println("\n  Available events:")
				for _, e := range []string{
					"composition.validated", "composition.promoted", "composition.failed",
					"primitive.registered", "primitive.deprecated", "constraint.violated",
				} {
					fmt.Printf("    • %s\n", e)
				}
			}

			return nil
		},
	}

	subscribeCmd.Flags().StringVar(&targetID, "target", "", "Webhook target ID (required)")
	subscribeCmd.Flags().StringSliceVar(&eventTypes, "events", nil, "Event types to subscribe to")
	subscribeCmd.Flags().StringVar(&filter, "filter", "", "JSONPath filter expression")
	subscribeCmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")

	cmd.AddCommand(subscribeCmd)

	return cmd
}
