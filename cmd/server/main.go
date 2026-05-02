package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/primitivelayers/primitivelayers/internal/server"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

func main() {
	port := flag.Int("port", 8080, "Server port")
	host := flag.String("host", "localhost", "Bind address")
	primitivesDir := flag.String("primitives", ".", "Directory containing primitive JSON files")
	flag.Parse()

	// Validate primitives directory to prevent path traversal
	cleanDir := filepath.Clean(*primitivesDir)
	if strings.Contains(cleanDir, "..") {
		log.Fatal("Error: --primitives path must not contain '..'")
	}

	reg := primitives.NewRegistry()

	// Load primitives from directory
	files, err := filepath.Glob(filepath.Join(cleanDir, "*.json"))
	if err != nil {
		log.Printf("Warning: glob pattern error for %s/*.json: %s", cleanDir, err)
	}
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
		log.Printf("Loaded primitive: %s v%s (%s)", p.ID, p.Version, p.Kind)
	}

	srv := server.New(server.Config{
		AppName:    "PrimitiveLayers Server",
		AppVersion: "0.1.0",
	}, reg)

	r := chi.NewRouter()
	r.Mount("/.well-known/primitivelayers", srv.Handler())

	addr := fmt.Sprintf("%s:%d", *host, *port)
	log.Printf("PrimitiveLayers server listening on %s (%d primitives loaded)", addr, reg.Count())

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
		log.Fatal(err)
	case <-ctx.Done():
		stop()
		log.Println("Shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			log.Fatal(err)
		}
	}
}
