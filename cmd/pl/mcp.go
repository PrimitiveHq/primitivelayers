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
	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/mcp"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Start an MCP server exposing PrimitiveLayers primitives as tools",
	Long:  `Start a Model Context Protocol (MCP) server that exposes PrimitiveLayers primitives as MCP tools. Supports stdio and SSE transports.`,
	RunE:  runMCP,
}

var (
	mcpTransport string
	mcpPort      int
	mcpDir       string
)

func mcpCommand() *cobra.Command {
	mcpCmd.Flags().StringVar(&mcpTransport, "transport", "stdio", "Transport type: stdio or sse")
	mcpCmd.Flags().IntVar(&mcpPort, "port", 3001, "Port for SSE transport")
	mcpCmd.Flags().StringVar(&mcpDir, "dir", ".", "Directory containing primitive definitions")
	return mcpCmd
}

func runMCP(cmd *cobra.Command, args []string) error {
	reg := primitives.NewRegistry()

	// Load primitives from directory
	primDir := filepath.Join(mcpDir, "src", "primitives")
	if _, err := os.Stat(primDir); os.IsNotExist(err) {
		primDir = mcpDir
	}

	files, err := filepath.Glob(filepath.Join(primDir, "*.json"))
	if err != nil {
		return fmt.Errorf("failed to scan primitives: %w", err)
	}

	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			log.Printf("warning: failed to read %s: %v", f, err)
			continue
		}
		var p primitives.Primitive
		if err := json.Unmarshal(data, &p); err != nil {
			log.Printf("warning: failed to parse %s: %v", f, err)
			continue
		}
		if errs := p.Validate(); len(errs) > 0 {
			log.Printf("warning: invalid primitive in %s: %v", f, errs[0].Message)
			continue
		}
		reg.Register(&p)
	}

	// Load project config for app name
	appName := "primitivelayers"
	appVersion := "0.1.0"
	configPath := filepath.Join(mcpDir, "pl.config.json")
	if data, err := os.ReadFile(configPath); err == nil {
		var cfg struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}
		if json.Unmarshal(data, &cfg) == nil {
			if cfg.Name != "" {
				appName = cfg.Name
			}
			if cfg.Version != "" {
				appVersion = cfg.Version
			}
		}
	}

	engine := compose.NewEngine(reg)
	bridge := mcp.NewBridge(reg, engine, appName, appVersion)

	switch mcpTransport {
	case "stdio":
		return runStdio(bridge)
	case "sse":
		return runSSE(bridge, mcpPort)
	default:
		return fmt.Errorf("unknown transport: %s (use stdio or sse)", mcpTransport)
	}
}

func runStdio(bridge *mcp.Bridge) error {
	transport := mcp.NewStdioTransport(bridge)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	return transport.Serve(ctx, os.Stdin, os.Stdout)
}

func runSSE(bridge *mcp.Bridge, port int) error {
	sseTransport := mcp.NewSSETransport(bridge)

	r := chi.NewRouter()
	r.Get("/mcp/sse", sseTransport.HandleSSE)
	r.Post("/mcp/message", sseTransport.HandleMessage)
	r.Get("/mcp/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","transport":"sse"}`))
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: r,
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}()

	log.Printf("MCP SSE server listening on :%d", port)
	log.Printf("  SSE endpoint: http://localhost:%d/mcp/sse", port)
	log.Printf("  Message endpoint: http://localhost:%d/mcp/message", port)

	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}
