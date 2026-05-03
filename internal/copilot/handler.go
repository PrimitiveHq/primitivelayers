package copilot

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Handler creates the HTTP handler for copilot API endpoints.
func Handler(cp *Copilot) chi.Router {
	r := chi.NewRouter()

	r.Post("/chat", handleChat(cp))
	r.Post("/suggest", handleSuggestAPI(cp))
	r.Post("/fix", handleFixAPI(cp))

	return r
}

func handleChat(cp *Copilot) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CopilotRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
			return
		}

		if req.Message == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "message is required"})
			return
		}

		resp := cp.Chat(r.Context(), req)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

func handleSuggestAPI(cp *Copilot) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CopilotRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
			return
		}

		if req.Composition == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "composition is required"})
			return
		}

		suggestions := cp.Suggest(r.Context(), req.Composition)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"suggestions": suggestions,
		})
	}
}

func handleFixAPI(cp *Copilot) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CopilotRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
			return
		}

		if req.Composition == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "composition is required"})
			return
		}

		result := cp.AutoFix(r.Context(), req.Composition)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
