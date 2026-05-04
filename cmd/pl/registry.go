package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/primitivelayers/primitivelayers/internal/federation"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

var federationConfigFile = ".pl-federation.json"

func registryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "registry",
		Short: "Manage federated registry mesh",
	}

	cmd.AddCommand(registryPeerCmd())
	cmd.AddCommand(registryHealthCmd())

	return cmd
}

func registryPeerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "peer",
		Short: "Manage federation peers",
	}

	cmd.AddCommand(registryPeerAddCmd())
	cmd.AddCommand(registryPeerRemoveCmd())
	cmd.AddCommand(registryPeerListCmd())

	return cmd
}

func registryPeerAddCmd() *cobra.Command {
	var (
		name      string
		endpoint  string
		namespace string
		trust     string
	)

	cmd := &cobra.Command{
		Use:   "add <peer-id>",
		Short: "Add a federation peer",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			peerID := args[0]
			if endpoint == "" {
				return fmt.Errorf("--endpoint is required")
			}

			trustLevel := federation.TrustReadOnly
			switch trust {
			case "full":
				trustLevel = federation.TrustFull
			case "readonly", "":
				trustLevel = federation.TrustReadOnly
			case "blocklist":
				trustLevel = federation.TrustBlocklist
			default:
				return fmt.Errorf("invalid trust level: %s (use full, readonly, or blocklist)", trust)
			}

			config := loadFederationConfig()
			fr := NewFederatedRegistry(primitives.NewRegistry(), config.Namespace)
			for _, p := range config.Peers {
				fr.AddPeer(&p)
			}

			peer := &federation.Peer{
				ID:         peerID,
				Name:       name,
				Endpoint:   endpoint,
				Namespace:  namespace,
				TrustLevel: trustLevel,
			}

			if err := fr.AddPeer(peer); err != nil {
				return err
			}

			config.Peers = append(config.Peers, *peer)
			saveFederationConfig(config)

			fmt.Printf("✅ Added peer %s (%s) with trust level %s\n", peerID, endpoint, trustLevel)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Peer display name")
	cmd.Flags().StringVar(&endpoint, "endpoint", "", "Peer endpoint URL (required)")
	cmd.Flags().StringVar(&namespace, "namespace", "", "Peer namespace (e.g., org/team)")
	cmd.Flags().StringVar(&trust, "trust", "readonly", "Trust level: full, readonly, blocklist")

	return cmd
}

func registryPeerRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <peer-id>",
		Short: "Remove a federation peer",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			peerID := args[0]
			config := loadFederationConfig()

			found := false
			filtered := make([]federation.Peer, 0)
			for _, p := range config.Peers {
				if p.ID == peerID {
					found = true
					continue
				}
				filtered = append(filtered, p)
			}

			if !found {
				return fmt.Errorf("peer not found: %s", peerID)
			}

			config.Peers = filtered
			saveFederationConfig(config)

			fmt.Printf("✅ Removed peer %s\n", peerID)
			return nil
		},
	}
}

func registryPeerListCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List federation peers",
		RunE: func(cmd *cobra.Command, args []string) error {
			config := loadFederationConfig()

			if len(config.Peers) == 0 {
				fmt.Println("No federation peers configured.")
				return nil
			}

			if output == "json" {
				data, _ := json.MarshalIndent(config.Peers, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			fmt.Printf("🔗 Federation Peers (%d)\n", len(config.Peers))
			for _, p := range config.Peers {
				fmt.Printf("  %s  %-20s  %s  trust=%s  status=%s\n",
					p.ID, p.Endpoint, p.Namespace, p.TrustLevel, p.Status)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&output, "output", "text", "Output format: text, json")
	return cmd
}

func registryHealthCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "health",
		Short: "Check health of all federation peers",
		RunE: func(cmd *cobra.Command, args []string) error {
			config := loadFederationConfig()
			if len(config.Peers) == 0 {
				fmt.Println("No federation peers configured.")
				return nil
			}

			fr := NewFederatedRegistry(primitives.NewRegistry(), config.Namespace)
			for _, p := range config.Peers {
				pCopy := p
				fr.AddPeer(&pCopy)
			}

			results := fr.CheckHealth()
			for id, status := range results {
				icon := "✅"
				if status != federation.PeerHealthy {
					icon = "❌"
				}
				fmt.Printf("  %s %s: %s\n", icon, id, status)
			}
			return nil
		},
	}
}

// Alias to avoid import conflicts
var NewFederatedRegistry = federation.NewFederatedRegistry

type federationConfig struct {
	Namespace string            `json:"namespace"`
	Peers     []federation.Peer `json:"peers"`
}

func loadFederationConfig() *federationConfig {
	config := &federationConfig{Namespace: "local"}
	data, err := os.ReadFile(federationConfigFile)
	if err != nil {
		return config
	}
	json.Unmarshal(data, config)
	return config
}

func saveFederationConfig(config *federationConfig) {
	data, _ := json.MarshalIndent(config, "", "  ")
	os.WriteFile(federationConfigFile, data, 0644)
}
