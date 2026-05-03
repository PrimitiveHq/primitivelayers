package webhook

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Handler creates the HTTP handler for webhook management endpoints.
func Handler(mgr *Manager) chi.Router {
	r := chi.NewRouter()

	r.Get("/targets", handleListTargets(mgr))
	r.Post("/targets", handleRegisterTarget(mgr))
	r.Delete("/targets/{id}", handleRemoveTarget(mgr))
	r.Get("/history", handleGetHistory(mgr))

	return r
}

func handleListTargets(mgr *Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		targets := mgr.ListTargets()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"targets": targets,
			"count":   len(targets),
		})
	}
}

func handleRegisterTarget(mgr *Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var target WebhookTarget
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&target); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
			return
		}

		if err := mgr.RegisterTarget(&target); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"target": target,
			"status": "registered",
		})
	}
}

func handleRemoveTarget(mgr *Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		mgr.RemoveTarget(id)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "removed"})
	}
}

func handleGetHistory(mgr *Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		history := mgr.GetHistory(100)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"deliveries": history,
			"count":      len(history),
		})
	}
}
