// Package subscribe implements real-time composition subscriptions via
// Server-Sent Events (SSE) and WebSocket, with in-memory pub/sub and
// optional auto-healing mode.
package subscribe

import (
	"encoding/json"
	"sync"
	"time"
)

// EventType identifies the type of composition change event.
type EventType string

const (
	EventPrimitiveAdded   EventType = "primitive.added"
	EventPrimitiveUpdated EventType = "primitive.updated"
	EventPrimitiveRemoved EventType = "primitive.removed"
	EventCompositionValid EventType = "composition.validated"

	// V2 lifecycle events
	EventCompositionPromoted   EventType = "composition.promoted"
	EventCompositionFailed     EventType = "composition.failed"
	EventPrimitiveRegistered   EventType = "primitive.registered"
	EventPrimitiveDeprecated   EventType = "primitive.deprecated"
	EventConstraintViolated    EventType = "constraint.violated"
)

// Event represents a change event in the composition system.
type Event struct {
	Type        EventType   `json:"type"`
	PrimitiveID string      `json:"primitive_id,omitempty"`
	Timestamp   time.Time   `json:"timestamp"`
	Data        interface{} `json:"data,omitempty"`
	Patch       *HealPatch  `json:"patch,omitempty"`
}

// HealPatch contains a suggested composition patch for auto-healing mode.
type HealPatch struct {
	Action      string      `json:"action"` // "update_version", "replace_primitive", "remove_primitive"
	PrimitiveID string      `json:"primitive_id"`
	Suggestion  interface{} `json:"suggestion,omitempty"`
	Reason      string      `json:"reason"`
}

// SubscriptionFilter controls which events a subscriber receives.
type SubscriptionFilter struct {
	EventTypes   []EventType `json:"event_types,omitempty"`
	PrimitiveIDs []string    `json:"primitive_ids,omitempty"`
	AutoHeal     bool        `json:"auto_heal,omitempty"`
}

// Subscriber represents a connected client receiving events.
type Subscriber struct {
	ID       string
	Filter   SubscriptionFilter
	Events   chan Event
	done     chan struct{}
	closeOnce sync.Once
}

// Close shuts down the subscriber's event channel.
func (s *Subscriber) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
	})
}

// Done returns a channel that's closed when the subscriber is shut down.
func (s *Subscriber) Done() <-chan struct{} {
	return s.done
}

// Hub manages pub/sub for composition change events.
type Hub struct {
	mu          sync.RWMutex
	subscribers map[string]*Subscriber
	nextID      int
}

// NewHub creates a new subscription hub.
func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[string]*Subscriber),
	}
}

// Subscribe creates a new subscriber with the given filter.
func (h *Hub) Subscribe(filter SubscriptionFilter) *Subscriber {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.nextID++
	sub := &Subscriber{
		ID:     json.Number(json.Number(string(rune('0' + h.nextID%10)))).String(),
		Filter: filter,
		Events: make(chan Event, 64),
		done:   make(chan struct{}),
	}
	// Use a proper ID
	sub.ID = generateSubID(h.nextID)
	h.subscribers[sub.ID] = sub

	return sub
}

// Unsubscribe removes a subscriber.
func (h *Hub) Unsubscribe(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if sub, ok := h.subscribers[id]; ok {
		sub.Close()
		delete(h.subscribers, id)
	}
}

// Publish sends an event to all matching subscribers.
func (h *Hub) Publish(event Event) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, sub := range h.subscribers {
		if matchesFilter(event, sub.Filter) {
			select {
			case sub.Events <- event:
			default:
				// Drop event if subscriber buffer is full
			}
		}
	}
}

// Count returns the number of active subscribers.
func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subscribers)
}

func matchesFilter(event Event, filter SubscriptionFilter) bool {
	if len(filter.EventTypes) > 0 {
		found := false
		for _, t := range filter.EventTypes {
			if t == event.Type {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if len(filter.PrimitiveIDs) > 0 && event.PrimitiveID != "" {
		found := false
		for _, id := range filter.PrimitiveIDs {
			if id == event.PrimitiveID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

func generateSubID(n int) string {
	return "sub_" + time.Now().Format("20060102150405") + "_" + string(rune('a'+n%26))
}
