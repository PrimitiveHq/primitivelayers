package subscribe

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// Handler creates the HTTP handler for subscription endpoints.
func Handler(hub *Hub) chi.Router {
	r := chi.NewRouter()

	r.Get("/subscribe", handleSSE(hub))
	r.Post("/subscribe", handleSubscribePost(hub))
	r.Get("/subscribers", handleListSubscribers(hub))

	return r
}

// handleSSE serves the SSE endpoint for real-time composition subscriptions.
func handleSSE(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming not supported", http.StatusInternalServerError)
			return
		}

		// Parse filter from query params
		filter := SubscriptionFilter{
			AutoHeal: r.URL.Query().Get("auto_heal") == "true",
		}
		if ids := r.URL.Query()["primitive_id"]; len(ids) > 0 {
			filter.PrimitiveIDs = ids
		}
		if types := r.URL.Query()["event_type"]; len(types) > 0 {
			for _, t := range types {
				filter.EventTypes = append(filter.EventTypes, EventType(t))
			}
		}

		sub := hub.Subscribe(filter)
		defer hub.Unsubscribe(sub.ID)

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		// Send subscription confirmation
		fmt.Fprintf(w, "event: subscribed\ndata: {\"id\":\"%s\"}\n\n", sub.ID)
		flusher.Flush()

		ctx := r.Context()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-sub.Done():
				return
			case event := <-sub.Events:
				data, _ := json.Marshal(event)
				fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
				flusher.Flush()
			case <-ticker.C:
				fmt.Fprintf(w, ": keepalive\n\n")
				flusher.Flush()
			}
		}
	}
}

// handleSubscribePost handles subscription requests via POST (for WebSocket-like clients).
func handleSubscribePost(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var filter SubscriptionFilter
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&filter); err != nil {
			http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
			return
		}

		sub := hub.Subscribe(filter)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"subscription_id": sub.ID,
			"filter":          sub.Filter,
			"message":         "use GET /compose/subscribe with Accept: text/event-stream for SSE stream",
		})
	}
}

// handleListSubscribers returns the current subscriber count.
func handleListSubscribers(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"active_subscribers": hub.Count(),
		})
	}
}
