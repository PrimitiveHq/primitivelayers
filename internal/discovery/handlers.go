// NOTE: This package is not currently used by any command. See internal/server/
// for the active discovery server used by cmd/pl and examples/dashboard.

// Deprecated: This package is not actively used. See internal/server/ instead.
package discovery

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/primitivelayers/primitivelayers/internal/composition"
	"github.com/primitivelayers/primitivelayers/internal/model"
)

// ManifestResponse is returned by GET /primitives/manifest.
type ManifestResponse struct {
	Version    string   `json:"version"`
	Primitives []string `json:"primitives"`
	Endpoints  struct {
		Discover string `json:"discover"`
		Compose  string `json:"compose"`
		Validate string `json:"validate"`
	} `json:"endpoints"`
}

// Handler implements the discovery HTTP handlers.
type Handler struct {
	logger   *zap.Logger
	resolver composition.PrimitiveResolver
}

// NewHandler creates a new discovery handler.
func NewHandler(logger *zap.Logger, resolver composition.PrimitiveResolver) *Handler {
	return &Handler{logger: logger, resolver: resolver}
}

// Manifest handles GET /primitives/manifest.
func (h *Handler) Manifest(w http.ResponseWriter, r *http.Request) {
	store, ok := h.resolver.(primitiveStore)
	if !ok {
		respondJSON(w, http.StatusOK, ManifestResponse{Version: "1.0.0"})
		return
	}

	prims := store.ListPrimitives()
	ids := make([]string, len(prims))
	for i, p := range prims {
		ids[i] = p.ID
	}

	resp := ManifestResponse{Version: "1.0.0"}
	resp.Primitives = ids
	resp.Endpoints.Discover = "/primitives/discover"
	resp.Endpoints.Compose = "/primitives/compose"
	resp.Endpoints.Validate = "/primitives/validate"

	respondJSON(w, http.StatusOK, resp)
}

// Discover handles GET /primitives/discover.
func (h *Handler) Discover(w http.ResponseWriter, r *http.Request) {
	store, ok := h.resolver.(primitiveStore)
	if !ok {
		respondJSON(w, http.StatusOK, []model.Primitive{})
		return
	}

	kind := r.URL.Query().Get("type")
	if len(kind) > 256 {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "type parameter too long"})
		return
	}
	prims := store.ListPrimitives()

	if kind != "" {
		filtered := make([]*model.Primitive, 0)
		for _, p := range prims {
			if string(p.Type) == kind {
				filtered = append(filtered, p)
			}
		}
		respondJSON(w, http.StatusOK, filtered)
		return
	}

	respondJSON(w, http.StatusOK, prims)
}

// GetPrimitive handles GET /primitives/{id}.
func (h *Handler) GetPrimitive(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	prim, ok := h.resolver.GetPrimitive(id)
	if !ok {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "primitive not found"})
		return
	}
	respondJSON(w, http.StatusOK, prim)
}

// primitiveStore extends PrimitiveResolver with listing capability.
type primitiveStore interface {
	composition.PrimitiveResolver
	ListPrimitives() []*model.Primitive
}

func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
	}
}
