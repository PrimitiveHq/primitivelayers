package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/primitivelayers/primitivelayers/internal/server"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func serveCmd() *cobra.Command {
	var (
		port int
		host string
		dir  string
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start a local development server with discovery endpoints",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runServe(host, port, dir)
		},
	}

	cmd.Flags().IntVar(&port, "port", 4200, "Port number")
	cmd.Flags().StringVar(&host, "host", "localhost", "Host")
	cmd.Flags().StringVar(&dir, "dir", "src/primitives", "Directory containing primitive JSON files")

	return cmd
}

func runServe(host string, port int, dir string) error {
	// Load primitives from project
	reg := primitives.NewRegistry()

	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		log.Printf("Warning: glob pattern error for %s/*.json: %s", dir, err)
	}
	if verbose {
		log.Printf("Loading primitives from %s/*.json: found %d files", dir, len(files))
	}
	if len(files) == 0 {
		files, err = filepath.Glob("*.json")
		if err != nil {
			log.Printf("Warning: glob pattern error for *.json: %s", err)
		}
		if verbose {
			log.Printf("Fallback: loading primitives from *.json: found %d files", len(files))
		}
	}

	loaded := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			log.Printf("Warning: could not read %s: %s", file, err)
			continue
		}

		var p primitives.Primitive
		if err := json.Unmarshal(data, &p); err != nil {
			log.Printf("Warning: could not parse %s: %s", file, err)
			continue
		}

		if errs := p.Validate(); len(errs) > 0 {
			log.Printf("Warning: %s has validation errors, skipping", file)
			continue
		}

		reg.Register(&p)
		loaded++
		if verbose {
			log.Printf("Registered %s v%s from %s", p.ID, p.Version, file)
		}
	}

	// Load project config
	appName := "PrimitiveLayers Dev"
	appVersion := "0.1.0"

	configData, err := os.ReadFile("pl.config.json")
	if err == nil {
		var config map[string]interface{}
		if err := json.Unmarshal(configData, &config); err != nil {
			log.Printf("warning: failed to parse pl.config.json: %v", err)
		} else {
			if name, ok := config["name"].(string); ok {
				appName = name
			}
			if ver, ok := config["version"].(string); ok {
				appVersion = ver
			}
		}
	}

	srv := server.New(server.Config{
		AppName:    appName,
		AppVersion: appVersion,
	}, reg)

	r := chi.NewRouter()
	r.Mount("/.well-known/primitivelayers", srv.Handler())

	addr := fmt.Sprintf("%s:%d", host, port)

	if verbose {
		log.Printf("Starting server on %s", addr)
	}

	fmt.Println("PrimitiveLayers Dev Server")
	fmt.Printf("├─ Discovery: http://%s/.well-known/primitivelayers/discover\n", addr)
	fmt.Printf("├─ Primitives: http://%s/.well-known/primitivelayers/primitives\n", addr)
	fmt.Printf("└─ %d primitives loaded\n\n", loaded)
	fmt.Println("Listening... (press Ctrl+C to stop)")

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		stop()
		log.Println("Shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpSrv.Shutdown(shutdownCtx)
	}
}
