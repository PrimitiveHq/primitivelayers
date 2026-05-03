package collab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

// Handler creates the HTTP handler for collaboration endpoints.
// Uses long-polling SSE for broad compatibility (no external WebSocket dependency).
func Handler(hub *Hub) chi.Router {
	r := chi.NewRouter()

	r.Get("/sessions", handleListSessions(hub))
	r.Post("/sessions/{id}/join", handleJoin(hub))
	r.Post("/sessions/{id}/leave", handleLeave(hub))
	r.Post("/sessions/{id}/op", handleOperation(hub))
	r.Post("/sessions/{id}/presence", handlePresenceUpdate(hub))
	r.Get("/sessions/{id}/state", handleGetState(hub))
	r.Get("/sessions/{id}/presence", handleGetPresence(hub))
	r.Get("/sessions/{id}/stream", handleStream(hub))

	return r
}

func handleListSessions(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids := hub.ListSessions()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"sessions": ids,
			"count":    len(ids),
		})
	}
}

func handleJoin(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")
		var req struct {
			UserID string `json:"user_id"`
			Name   string `json:"name"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
			return
		}
		if req.UserID == "" {
			http.Error(w, `{"error":"user_id is required"}`, http.StatusBadRequest)
			return
		}

		session := hub.GetOrCreateSession(sessionID)
		session.Join(req.UserID, req.Name)

		tree, version := session.GetState()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"session_id":  sessionID,
			"version":     version,
			"composition": tree,
			"presence":    session.GetPresence(),
		})
	}
}

func handleLeave(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")
		var req struct {
			UserID string `json:"user_id"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
			return
		}

		session, ok := hub.GetSession(sessionID)
		if !ok {
			http.Error(w, `{"error":"session not found"}`, http.StatusNotFound)
			return
		}
		session.Leave(req.UserID)
		hub.RemoveSession(sessionID)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "left"})
	}
}

func handleOperation(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")
		session, ok := hub.GetSession(sessionID)
		if !ok {
			http.Error(w, `{"error":"session not found"}`, http.StatusNotFound)
			return
		}

		var op Operation
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&op); err != nil {
			http.Error(w, `{"error":"invalid operation"}`, http.StatusBadRequest)
			return
		}

		if err := session.ApplyOperation(op); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"version": session.Version,
			"status":  "applied",
		})
	}
}

func handlePresenceUpdate(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")
		session, ok := hub.GetSession(sessionID)
		if !ok {
			http.Error(w, `{"error":"session not found"}`, http.StatusNotFound)
			return
		}

		var req struct {
			UserID    string `json:"user_id"`
			CursorPos string `json:"cursor_pos"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
			return
		}

		session.UpdatePresence(req.UserID, req.CursorPos)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
	}
}

func handleGetState(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")
		session, ok := hub.GetSession(sessionID)
		if !ok {
			http.Error(w, `{"error":"session not found"}`, http.StatusNotFound)
			return
		}

		tree, version := session.GetState()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"session_id":   sessionID,
			"version":      version,
			"composition":  tree,
			"participants": session.ParticipantCount(),
		})
	}
}

func handleGetPresence(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "id")
		session, ok := hub.GetSession(sessionID)
		if !ok {
			http.Error(w, `{"error":"session not found"}`, http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"presence": session.GetPresence(),
		})
	}
}

// handleStream serves SSE for real-time collaboration updates.
func handleStream(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming not supported", http.StatusInternalServerError)
			return
		}

		sessionID := chi.URLParam(r, "id")
		userID := r.URL.Query().Get("user_id")
		name := r.URL.Query().Get("name")
		if userID == "" {
			http.Error(w, `{"error":"user_id query param required"}`, http.StatusBadRequest)
			return
		}

		session := hub.GetOrCreateSession(sessionID)
		participant := session.Join(userID, name)
		defer func() {
			session.Leave(userID)
			hub.RemoveSession(sessionID)
		}()

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		// Send initial state
		tree, ver := session.GetState()
		syncData, _ := json.Marshal(map[string]interface{}{
			"composition": tree,
			"version":     ver,
			"presence":    session.GetPresence(),
		})
		fmt.Fprintf(w, "event: sync\ndata: %s\n\n", syncData)
		flusher.Flush()

		ctx := r.Context()
		heartbeat := time.NewTicker(15 * time.Second)
		defer heartbeat.Stop()

		// Stale presence cleanup
		var cleanupOnce sync.Once
		go func() {
			<-ctx.Done()
			cleanupOnce.Do(func() {})
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case <-participant.Done():
				return
			case msg := <-participant.Send:
				fmt.Fprintf(w, "data: %s\n\n", msg)
				flusher.Flush()
			case <-heartbeat.C:
				fmt.Fprintf(w, ": heartbeat\n\n")
				flusher.Flush()
			}
		}
	}
}
