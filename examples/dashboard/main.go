package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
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
	reg := primitives.NewRegistry()

	// Try loading primitives from JSON files first
	loaded := loadPrimitivesFromJSON(reg)
	if loaded == 0 {
		// Fall back to hardcoded primitives
		registerDashboardPrimitives(reg)
		log.Printf("Loaded %d hardcoded primitives (no JSON files found in primitives/)", reg.Count())
	} else {
		log.Printf("Loaded %d primitives from JSON files", loaded)
	}

	srv := server.New(server.Config{
		AppName:        "ExampleDashboard",
		AppVersion:     "1.0.0",
		AppDescription: "A composable dashboard application with PrimitiveLayers",
		Publisher:      "@primitivelayers",
		RenderTargets:  []string{"html", "json-tree"},
	}, reg)

	r := chi.NewRouter()
	r.Mount("/.well-known/primitivelayers", srv.Handler())

	// Serve a simple landing page
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		nonce := generateNonce()
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Security-Policy", fmt.Sprintf("default-src 'self'; style-src 'nonce-%s'", nonce))
		html := strings.Replace(dashboardHTML, "<style>", fmt.Sprintf(`<style nonce="%s">`, nonce), 1)
		fmt.Fprint(w, html)
	})

	addr := "localhost:8080"
	log.Printf("ExampleDashboard running at http://%s", addr)
	log.Printf("Discovery: http://%s/.well-known/primitivelayers/discover", addr)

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

func generateNonce() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Printf("warning: failed to generate nonce: %v", err)
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

func loadPrimitivesFromJSON(reg *primitives.Registry) int {
	files, err := filepath.Glob("primitives/*.json")
	if err != nil {
		log.Printf("Warning: glob error for primitives/*.json: %s", err)
		return 0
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
	}
	return loaded
}

func registerDashboardPrimitives(reg *primitives.Registry) {
	// Layout: Grid
	reg.Register(&primitives.Primitive{
		ID:      "layout-grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent: primitives.Intent{
			Primary:     "arrange-children-in-grid",
			Description: "Arranges child primitives in a responsive CSS grid layout",
			Categories:  []string{"layout", "grid", "responsive"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"columns": map[string]interface{}{
						"type": "integer", "minimum": 1, "maximum": 12, "default": 2,
						"description": "Number of grid columns",
					},
					"gap": map[string]interface{}{
						"type": "string", "default": "16px",
						"description": "Gap between grid items",
					},
				},
			},
			Slots: []primitives.SlotDeclaration{
				{Name: "default", AllowedKinds: []string{"ui", "layout", "composite"}},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			CanContain:  []string{"*"},
			AllowedIn:   []string{"layout-*", "root", "data-*"},
			MinChildren: 1,
			MaxChildren: 50,
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "Grid Layout",
			Tags:        []string{"layout", "grid"},
			Author:      "PrimitiveLayers Core",
		},
	})

	// Layout: Stack
	reg.Register(&primitives.Primitive{
		ID:      "layout-stack",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent: primitives.Intent{
			Primary:     "arrange-children-stack",
			Description: "Arranges child primitives in a vertical stack",
			Categories:  []string{"layout", "stack", "vertical"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"gap": map[string]interface{}{
						"type": "string", "default": "16px",
						"description": "Gap between stacked items",
					},
					"padding": map[string]interface{}{
						"type": "string", "default": "0",
					},
				},
			},
			Slots: []primitives.SlotDeclaration{
				{Name: "default"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			CanContain: []string{"*"},
			AllowedIn:  []string{"layout-*", "root", "data-*"},
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "Stack Layout",
			Tags:        []string{"layout", "stack"},
			Author:      "PrimitiveLayers Core",
		},
	})

	// UI: Metric Card
	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.2.0",
		Kind:    primitives.KindUI,
		Intent: primitives.Intent{
			Primary:     "display-single-metric",
			Description: "Displays a single numeric metric with optional trend indicator and sparkline",
			Categories:  []string{"visualization", "metrics", "dashboard"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type":     "object",
				"required": []string{"metric"},
				"properties": map[string]interface{}{
					"metric":         map[string]interface{}{"type": "string", "description": "The metric identifier to display"},
					"label":          map[string]interface{}{"type": "string", "description": "Display label for the metric"},
					"format":         map[string]interface{}{"type": "string", "enum": []string{"number", "currency", "percentage", "duration", "bytes"}, "default": "number"},
					"show_trend":     map[string]interface{}{"type": "boolean", "default": false},
					"show_sparkline": map[string]interface{}{"type": "boolean", "default": false},
					"size":           map[string]interface{}{"type": "string", "enum": []string{"small", "medium", "large"}, "default": "medium"},
				},
			},
			InputPorts: []primitives.Port{
				{Name: "data", Description: "External data input"},
			},
			OutputPorts: []primitives.Port{
				{Name: "selected_metric", Description: "Emitted when clicked"},
			},
			Events: []primitives.EventDeclaration{
				{Name: "metric-click", Description: "Fired when the metric card is clicked"},
				{Name: "threshold-breached", Description: "Fired when a threshold is crossed"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn:    []string{"layout-*", "dashboard-*"},
			MaxInstances: 20,
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "Metric Card",
			Tags:        []string{"dashboard", "metrics", "kpi", "visualization"},
			Author:      "PrimitiveLayers Core",
		},
	})

	// UI: Timeseries Chart
	reg.Register(&primitives.Primitive{
		ID:      "timeseries-chart",
		Version: "2.0.0",
		Kind:    primitives.KindUI,
		Intent: primitives.Intent{
			Primary:     "display-time-series-data",
			Description: "Interactive time series chart with zoom, pan, and multiple series support",
			Categories:  []string{"visualization", "charts", "time-series"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type":     "object",
				"required": []string{"metrics"},
				"properties": map[string]interface{}{
					"metrics":    map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Metric IDs to display"},
					"range":      map[string]interface{}{"type": "string", "default": "7d", "description": "Time range"},
					"chart_type": map[string]interface{}{"type": "string", "enum": []string{"line", "bar", "area"}, "default": "line"},
				},
			},
			InputPorts: []primitives.Port{
				{Name: "data", Description: "Chart data"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"layout-*"},
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "Time Series Chart",
			Tags:        []string{"chart", "time-series", "visualization"},
			Author:      "PrimitiveLayers Core",
		},
	})

	// UI: Data Table
	reg.Register(&primitives.Primitive{
		ID:      "data-table",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent: primitives.Intent{
			Primary:     "display-tabular-data",
			Description: "Sortable, filterable data table for displaying structured data",
			Categories:  []string{"visualization", "table", "data"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"columns":    map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "object"}},
					"page_size":  map[string]interface{}{"type": "integer", "default": 20},
					"sortable":   map[string]interface{}{"type": "boolean", "default": true},
					"filterable": map[string]interface{}{"type": "boolean", "default": true},
				},
			},
			InputPorts: []primitives.Port{
				{Name: "data", Description: "Table data"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"layout-*"},
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "Data Table",
			Tags:        []string{"table", "data", "visualization"},
			Author:      "PrimitiveLayers Core",
		},
	})

	// UI: Filter Bar
	reg.Register(&primitives.Primitive{
		ID:      "filter-bar",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent: primitives.Intent{
			Primary:     "filter-data-source",
			Description: "Global filter controls for data-driven dashboards",
			Categories:  []string{"filter", "controls", "data"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"filters": map[string]interface{}{
						"type": "array", "items": map[string]interface{}{
							"type": "object", "properties": map[string]interface{}{
								"field": map[string]interface{}{"type": "string"},
								"type":  map[string]interface{}{"type": "string", "enum": []string{"text", "select", "multi-select", "date-range"}},
							},
						},
					},
				},
			},
			InputPorts: []primitives.Port{
				{Name: "data", Description: "Unfiltered data"},
			},
			OutputPorts: []primitives.Port{
				{Name: "filtered_data", Description: "Filtered data output"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn:    []string{"layout-*"},
			MaxInstances: 1,
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "Filter Bar",
			Tags:        []string{"filter", "controls"},
			Author:      "PrimitiveLayers Core",
		},
	})

	// Data Source: API
	reg.Register(&primitives.Primitive{
		ID:      "api-data-source",
		Version: "1.0.0",
		Kind:    primitives.KindDataSource,
		Intent: primitives.Intent{
			Primary:     "fetch-api-data",
			Description: "Connects to REST or GraphQL APIs to fetch data for descendant primitives",
			Categories:  []string{"data", "api", "rest"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"url":              map[string]interface{}{"type": "string", "description": "API endpoint URL"},
					"method":           map[string]interface{}{"type": "string", "enum": []string{"GET", "POST"}, "default": "GET"},
					"refresh_interval": map[string]interface{}{"type": "integer", "description": "Refresh interval in seconds"},
				},
			},
			OutputPorts: []primitives.Port{
				{Name: "data", Description: "Fetched data output"},
			},
			Slots: []primitives.SlotDeclaration{
				{Name: "content"},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			CanContain: []string{"*"},
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "API Data Source",
			Tags:        []string{"data", "api"},
			Author:      "PrimitiveLayers Core",
		},
	})
}

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>PrimitiveLayers — Example Dashboard</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #0f172a; color: #e2e8f0; padding: 2rem; }
    h1 { font-size: 1.5rem; margin-bottom: 0.5rem; }
    .subtitle { color: #94a3b8; margin-bottom: 2rem; }
    .card { background: #1e293b; border-radius: 12px; padding: 1.5rem; margin-bottom: 1rem; }
    .card h2 { font-size: 1rem; color: #38bdf8; margin-bottom: 0.5rem; }
    pre { background: #0f172a; border-radius: 8px; padding: 1rem; overflow-x: auto; font-size: 0.85rem; }
    code { color: #a5f3fc; }
    .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(350px, 1fr)); gap: 1rem; }
    a { color: #38bdf8; }
    .badge { display: inline-block; background: #38bdf8; color: #0f172a; padding: 0.2rem 0.6rem; border-radius: 4px; font-size: 0.75rem; font-weight: 600; margin-right: 0.5rem; }
  </style>
</head>
<body>
  <h1>🧱 PrimitiveLayers — Example Dashboard</h1>
  <p class="subtitle">A composable dashboard application with PrimitiveLayers primitives</p>

  <div class="grid">
    <div class="card">
      <h2>Discovery Endpoint</h2>
      <p>Agents discover available primitives via:</p>
      <pre><code>GET <a href="/.well-known/primitivelayers/discover">/.well-known/primitivelayers/discover</a></code></pre>
    </div>

    <div class="card">
      <h2>Available Primitives</h2>
      <pre><code>GET <a href="/.well-known/primitivelayers/primitives">/.well-known/primitivelayers/primitives</a></code></pre>
      <div style="margin-top: 0.5rem;">
        <span class="badge">layout-grid</span>
        <span class="badge">layout-stack</span>
        <span class="badge">metric-card</span>
        <span class="badge">timeseries-chart</span>
        <span class="badge">data-table</span>
        <span class="badge">filter-bar</span>
        <span class="badge">api-data-source</span>
      </div>
    </div>

    <div class="card">
      <h2>Validate Compositions</h2>
      <pre><code>POST /.well-known/primitivelayers/compose/validate

{
  "composition": {
    "root": {
      "primitive": "layout-grid",
      "config": { "columns": 2 },
      "children": [
        {
          "slot": "default",
          "primitive": "metric-card",
          "config": { "metric": "revenue", "format": "currency" }
        }
      ]
    },
    "data_pipes": []
  }
}</code></pre>
    </div>

    <div class="card">
      <h2>Health Check</h2>
      <pre><code>GET <a href="/.well-known/primitivelayers/health">/.well-known/primitivelayers/health</a></code></pre>
    </div>
  </div>
</body>
</html>`
