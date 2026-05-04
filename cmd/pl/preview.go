package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/primitivelayers/primitivelayers/internal/preview"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func previewCmd() *cobra.Command {
	var (
		port  int
		dir   string
	)

	cmd := &cobra.Command{
		Use:   "preview",
		Short: "Start live composition preview server",
		Long:  "Watch primitive and composition files for changes, re-validate on change, and serve a live preview UI with instant updates.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat(dir); os.IsNotExist(err) {
				return fmt.Errorf("watch directory does not exist: %s", dir)
			}

			reg := primitives.NewRegistry()
			srv := preview.NewServer(dir, port, reg)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
			go func() {
				<-sigCh
				fmt.Println("\nShutting down preview server...")
				cancel()
			}()

			fmt.Printf("⚡ PrimitiveLayers Preview Server\n")
			fmt.Printf("  URL: http://localhost:%d\n", port)
			fmt.Printf("  Watching: %s\n", dir)
			fmt.Printf("  Press Ctrl+C to stop\n\n")

			return srv.Start(ctx)
		},
	}

	cmd.Flags().IntVar(&port, "port", 4300, "Preview server port")
	cmd.Flags().StringVar(&dir, "dir", ".", "Directory to watch for changes")

	return cmd
}
