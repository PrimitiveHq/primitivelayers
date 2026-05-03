package policy

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// Handler creates the HTTP handler for policy management API.
func Handler(engine *Engine) chi.Router {
	r := chi.NewRouter()
	h := &policyHandler{engine: engine}

	r.Get("/", h.listPolicies)
	r.Post("/", h.createPolicy)
	r.Get("/{id}", h.getPolicy)
	r.Put("/{id}", h.updatePolicy)
	r.Delete("/{id}", h.deletePolicy)
	r.Get("/audit", h.auditLog)

	return r
}

type policyHandler struct {
	engine *Engine
}

func (h *policyHandler) listPolicies(w http.ResponseWriter, r *http.Request) {
	policies := h.engine.ListPolicies()
	writeJSONResp(w, http.StatusOK, map[string]interface{}{
		"policies": policies,
		"total":    len(policies),
	})
}

func (h *policyHandler) createPolicy(w http.ResponseWriter, r *http.Request) {
	var pol Policy
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&pol); err != nil {
		writeJSONResp(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if err := h.engine.AddPolicy(&pol); err != nil {
		writeJSONResp(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSONResp(w, http.StatusCreated, pol)
}

func (h *policyHandler) getPolicy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	pol, ok := h.engine.GetPolicy(id)
	if !ok {
		writeJSONResp(w, http.StatusNotFound, map[string]string{"error": "policy not found"})
		return
	}
	writeJSONResp(w, http.StatusOK, pol)
}

func (h *policyHandler) updatePolicy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var pol Policy
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&pol); err != nil {
		writeJSONResp(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	pol.ID = id
	if err := h.engine.UpdatePolicy(&pol); err != nil {
		writeJSONResp(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSONResp(w, http.StatusOK, pol)
}

func (h *policyHandler) deletePolicy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.engine.RemovePolicy(id)
	w.WriteHeader(http.StatusNoContent)
}

func (h *policyHandler) auditLog(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}
	entries := h.engine.AuditLog(limit)
	writeJSONResp(w, http.StatusOK, map[string]interface{}{
		"entries": entries,
		"total":   len(entries),
	})
}

func writeJSONResp(w http.ResponseWriter, status int, v interface{}) {
	buf, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(buf)
}
