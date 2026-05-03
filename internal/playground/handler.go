// Package playground serves an embedded browser-based UI for visually
// composing primitives with drag-and-drop, real-time constraint validation,
// and composition JSON export.
package playground

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

//go:embed templates/*.html
var templateFS embed.FS

// Config configures the playground server.
type Config struct {
	BasePath string // URL prefix, e.g. "/playground"
}

// Handler creates the HTTP handler for the playground UI.
func Handler(registry *primitives.Registry, engine *compose.Engine, cfg Config) chi.Router {
	r := chi.NewRouter()
	h := &handler{registry: registry, engine: engine, cfg: cfg}

	r.Get("/", h.servePlayground)
	r.Get("/api/primitives", h.listPrimitives)
	r.Post("/api/validate", h.validateComposition)
	r.Post("/api/export", h.exportComposition)

	return r
}

type handler struct {
	registry *primitives.Registry
	engine   *compose.Engine
	cfg      Config
}

func (h *handler) servePlayground(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFS(templateFS, "templates/playground.html")
	if err != nil {
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	prims := h.registry.List()
	summaries := make([]map[string]interface{}, 0, len(prims))
	for _, p := range prims {
		summaries = append(summaries, map[string]interface{}{
			"id":          p.ID,
			"version":     p.Version,
			"kind":        p.Kind,
			"intent":      p.Intent.Primary,
			"description": p.Intent.Description,
		})
	}

	primJSON, _ := json.Marshal(summaries)

	data := map[string]interface{}{
		"Title":      "PrimitiveLayers Playground",
		"Primitives": template.JS(primJSON),
		"BasePath":   h.cfg.BasePath,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.Execute(w, data)
}

func (h *handler) listPrimitives(w http.ResponseWriter, r *http.Request) {
	prims := h.registry.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"primitives": prims,
		"total":      len(prims),
	})
}

func (h *handler) validateComposition(w http.ResponseWriter, r *http.Request) {
	var req compose.ValidateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	result := h.engine.Validate(r.Context(), req)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *handler) exportComposition(w http.ResponseWriter, r *http.Request) {
	var tree compose.CompositionTree
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&tree); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid composition"})
		return
	}

	exported, _ := json.MarshalIndent(map[string]interface{}{
		"composition": tree,
	}, "", "  ")

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=composition.json")
	w.Write(exported)
}
