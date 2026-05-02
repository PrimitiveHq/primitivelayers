// NOTE: This package is not currently used by any command. See internal/server/
// for the active discovery server used by cmd/pl and examples/dashboard.
// This package defines a full REST API combining discovery, composition, and
// registry endpoints using chi and zap, but no cmd/ entry point wires it up.

// Deprecated: This package is not actively used. See internal/server/ instead.
package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/primitivelayers/primitivelayers/internal/model"
	"github.com/primitivelayers/primitivelayers/internal/registry"
)

// Handlers provides registry-specific HTTP handlers.
type Handlers struct {
	logger   *zap.Logger
	registry *registry.Service
}

// NewHandlers creates registry handlers.
func NewHandlers(logger *zap.Logger, reg *registry.Service) *Handlers {
	return &Handlers{logger: logger, registry: reg}
}

// ListSets handles GET /registry/sets.
func (h *Handlers) ListSets(w http.ResponseWriter, r *http.Request) {
	sets := h.registry.ListSets()
	respondJSON(w, http.StatusOK, sets)
}

// GetSet handles GET /registry/sets/{id}.
func (h *Handlers) GetSet(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	set, ok := h.registry.GetSet(id)
	if !ok {
		respondJSON(w, http.StatusNotFound, map[string]string{"error": "set not found"})
		return
	}
	respondJSON(w, http.StatusOK, set)
}

// PublishSet handles POST /registry/sets.
func (h *Handlers) PublishSet(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
	var set model.PrimitiveSet
	if err := json.NewDecoder(r.Body).Decode(&set); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if set.ID == "" || set.PublisherID == "" || set.Name == "" || set.Version == "" {
		respondJSON(w, http.StatusBadRequest, map[string]string{"error": "id, publisher_id, name, and version are required"})
		return
	}

	if err := h.registry.PublishSet(&set); err != nil {
		h.logger.Error("publish set failed", zap.Error(err))
		respondJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "failed to publish primitive set"})
		return
	}

	respondJSON(w, http.StatusCreated, set)
}

// ListPrimitives handles GET /registry/primitives.
func (h *Handlers) ListPrimitives(w http.ResponseWriter, r *http.Request) {
	prims := h.registry.ListPrimitives()
	respondJSON(w, http.StatusOK, prims)
}

func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
	}
}
