package composition

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

// ApplyHandler exposes HTTP endpoints for composing and validating compositions.
type ApplyHandler struct {
	engine *Engine
}

// NewApplyHandler creates a new ApplyHandler.
func NewApplyHandler(engine *Engine) *ApplyHandler {
	return &ApplyHandler{engine: engine}
}

// HandleCompose processes POST /primitives/compose.
func (h *ApplyHandler) HandleCompose(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
	var comp model.Composition
	if err := json.NewDecoder(r.Body).Decode(&comp); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	result := h.engine.Validate(&comp)
	if !result.Valid {
		writeJSON(w, http.StatusUnprocessableEntity, result)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"composition": comp,
		"validation":  result,
	})
}

// HandleValidate processes POST /primitives/validate.
func (h *ApplyHandler) HandleValidate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
	var comp model.Composition
	if err := json.NewDecoder(r.Body).Decode(&comp); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	result := h.engine.Validate(&comp)
	writeJSON(w, http.StatusOK, result)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
	}
}
