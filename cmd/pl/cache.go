package main

import (
	"encoding/json"
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/localcache"
	"github.com/spf13/cobra"
)

func pullCmd() *cobra.Command {
	var (
		serverURL string
		cacheDir  string
	)

	cmd := &cobra.Command{
		Use:   "pull",
		Short: "Sync primitives from remote registry to local cache",
		RunE: func(cmd *cobra.Command, args []string) error {
			cache, err := localcache.NewCache(cacheDir)
			if err != nil {
				return fmt.Errorf("failed to open cache: %w", err)
			}

			if serverURL != "" {
				if err := cache.SetServerURL(serverURL); err != nil {
					return fmt.Errorf("failed to set server URL: %w", err)
				}
			}

			status := cache.Status()
			fmt.Printf("📥 Pull from: %s\n", status.ServerURL)
			fmt.Printf("   Cache dir: %s\n", status.CacheDir)
			fmt.Printf("   ETag: %s\n", cache.GetETag())

			// In a full implementation, this would make HTTP requests to the server.
			// For now, we mark sync state and demonstrate the flow.
			fmt.Println("   ℹ️  Remote sync requires a running PrimitiveLayers server")
			fmt.Printf("   Cached primitives: %d\n", status.CachedCount)

			return nil
		},
	}

	cmd.Flags().StringVar(&serverURL, "server", "", "Remote server URL")
	cmd.Flags().StringVar(&cacheDir, "cache-dir", "", "Cache directory (default: ~/.pl/cache)")

	return cmd
}

func pushCmd() *cobra.Command {
	var (
		cacheDir string
		dryRun   bool
	)

	cmd := &cobra.Command{
		Use:   "push",
		Short: "Publish local changes to remote registry",
		RunE: func(cmd *cobra.Command, args []string) error {
			cache, err := localcache.NewCache(cacheDir)
			if err != nil {
				return fmt.Errorf("failed to open cache: %w", err)
			}

			status := cache.Status()
			if status.ServerURL == "" {
				return fmt.Errorf("no server URL configured; use 'pl pull --server <url>' first")
			}

			if dryRun {
				fmt.Println("🔍 Dry-run push:")
			} else {
				fmt.Println("📤 Pushing to:", status.ServerURL)
			}
			fmt.Printf("   Cached primitives: %d\n", status.CachedCount)
			fmt.Println("   ℹ️  Remote push requires a running PrimitiveLayers server")

			return nil
		},
	}

	cmd.Flags().StringVar(&cacheDir, "cache-dir", "", "Cache directory (default: ~/.pl/cache)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview changes without pushing")

	return cmd
}

func statusCmd() *cobra.Command {
	var (
		cacheDir   string
		jsonOutput bool
	)

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show sync state between local cache and remote registry",
		RunE: func(cmd *cobra.Command, args []string) error {
			cache, err := localcache.NewCache(cacheDir)
			if err != nil {
				return fmt.Errorf("failed to open cache: %w", err)
			}

			status := cache.Status()

			if jsonOutput {
				data, _ := json.MarshalIndent(status, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			staleIcon := "🟢"
			if status.IsStale {
				staleIcon = "🟡"
			}

			fmt.Printf("%s Cache Status\n", staleIcon)
			fmt.Printf("  Directory: %s\n", status.CacheDir)
			fmt.Printf("  Cached primitives: %d\n", status.CachedCount)
			if !status.LastSync.IsZero() {
				fmt.Printf("  Last sync: %s\n", status.LastSync.Format("2006-01-02 15:04:05"))
			} else {
				fmt.Printf("  Last sync: never\n")
			}
			if status.ServerURL != "" {
				fmt.Printf("  Server: %s\n", status.ServerURL)
			}
			if status.IsStale {
				fmt.Println("  ⚠ Cache is stale (>24h since last sync). Run 'pl pull' to update.")
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&cacheDir, "cache-dir", "", "Cache directory (default: ~/.pl/cache)")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")

	return cmd
}

func lockCmd() *cobra.Command {
	var (
		cacheDir string
		output   string
	)

	cmd := &cobra.Command{
		Use:   "lock",
		Short: "Generate pl.lock file from cached primitives",
		RunE: func(cmd *cobra.Command, args []string) error {
			cache, err := localcache.NewCache(cacheDir)
			if err != nil {
				return fmt.Errorf("failed to open cache: %w", err)
			}

			if err := cache.GenerateLockFile(output); err != nil {
				return err
			}

			fmt.Printf("🔒 Lock file generated: %s (%d primitives)\n", output, cache.Count())
			return nil
		},
	}

	cmd.Flags().StringVar(&cacheDir, "cache-dir", "", "Cache directory (default: ~/.pl/cache)")
	cmd.Flags().StringVar(&output, "output", "pl.lock", "Output file path")

	return cmd
}
