package advisor

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Handler creates the HTTP handler for the advisor API.
func Handler(a *Advisor) chi.Router {
	r := chi.NewRouter()
	h := &advisorHandler{advisor: a}

	r.Post("/advise", h.advise)

	return r
}

type advisorHandler struct {
	advisor *Advisor
}

func (h *advisorHandler) advise(w http.ResponseWriter, r *http.Request) {
	var req AdvisRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	if req.Intent == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "intent is required"})
		return
	}

	resp := h.advisor.Advise(r.Context(), req)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
