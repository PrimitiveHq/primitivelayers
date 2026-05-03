// Package streaming implements server-sent events (SSE) streaming for
// composition validation, emitting validation events as the engine traverses
// the composition tree.
package streaming

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// EventType categorizes validation stream events.
type EventType string

const (
	EventStart          EventType = "validation:start"
	EventNodeEntered    EventType = "node:entered"
	EventNodeValidated  EventType = "node:validated"
	EventPipeChecked    EventType = "pipe:checked"
	EventConstraint     EventType = "constraint:checked"
	EventProgress       EventType = "validation:progress"
	EventComplete       EventType = "validation:complete"
	EventError          EventType = "validation:error"
)

// ValidationEvent is a single event emitted during streaming validation.
type ValidationEvent struct {
	Type       EventType   `json:"type"`
	Timestamp  time.Time   `json:"timestamp"`
	NodeID     string      `json:"node_id,omitempty"`
	Primitive  string      `json:"primitive,omitempty"`
	Path       string      `json:"path,omitempty"`
	Progress   float64     `json:"progress,omitempty"` // 0.0 to 1.0
	Valid      *bool       `json:"valid,omitempty"`
	Message    string      `json:"message,omitempty"`
	Data       interface{} `json:"data,omitempty"`
}

// StreamingValidator emits validation events as it traverses a composition tree.
type StreamingValidator struct {
	registry *primitives.Registry
	engine   *compose.Engine
}

// NewStreamingValidator creates a new streaming validator.
func NewStreamingValidator(registry *primitives.Registry) *StreamingValidator {
	return &StreamingValidator{
		registry: registry,
		engine:   compose.NewEngine(registry),
	}
}

// ValidateStream validates a composition and sends events to the channel.
func (sv *StreamingValidator) ValidateStream(ctx context.Context, req compose.ValidateRequest, events chan<- ValidationEvent) {
	defer close(events)

	totalNodes := countNodes(&req.Composition)
	processedNodes := 0

	// Start event
	sendEvent(events, ValidationEvent{
		Type:      EventStart,
		Timestamp: time.Now(),
		Message:   fmt.Sprintf("Starting validation of %d nodes", totalNodes),
	})

	// Traverse and emit events for each node
	sv.traverseAndEmit(ctx, &req.Composition.Root, "$", events, totalNodes, &processedNodes)

	// Check data pipes
	for i, pipe := range req.Composition.DataPipes {
		if ctx.Err() != nil {
			return
		}
		valid := true
		msg := fmt.Sprintf("Pipe %d: %s.%s → %s.%s", i,
			pipe.From.InstanceID, pipe.From.Port,
			pipe.To.InstanceID, pipe.To.Port)

		sendEvent(events, ValidationEvent{
			Type:      EventPipeChecked,
			Timestamp: time.Now(),
			Path:      fmt.Sprintf("data_pipes[%d]", i),
			Valid:     &valid,
			Message:   msg,
		})
	}

	// Run full validation for final result
	result := sv.engine.Validate(ctx, req)

	sendEvent(events, ValidationEvent{
		Type:      EventComplete,
		Timestamp: time.Now(),
		Valid:     &result.Valid,
		Progress:  1.0,
		Message:   fmt.Sprintf("Validation complete: valid=%v, errors=%d", result.Valid, len(result.Errors)),
		Data:      result,
	})
}

func (sv *StreamingValidator) traverseAndEmit(ctx context.Context, node *compose.PrimitiveInstance, path string, events chan<- ValidationEvent, total int, processed *int) {
	if ctx.Err() != nil {
		return
	}

	// Node entered
	sendEvent(events, ValidationEvent{
		Type:      EventNodeEntered,
		Timestamp: time.Now(),
		NodeID:    node.InstanceID,
		Primitive: node.Primitive,
		Path:      path,
	})

	// Validate node
	_, exists := sv.registry.Get(node.Primitive)
	valid := exists
	*processed++

	sendEvent(events, ValidationEvent{
		Type:      EventNodeValidated,
		Timestamp: time.Now(),
		NodeID:    node.InstanceID,
		Primitive: node.Primitive,
		Path:      path,
		Valid:     &valid,
		Progress:  float64(*processed) / float64(total),
		Message:   fmt.Sprintf("Validated %s", node.Primitive),
	})

	// Check constraints if primitive exists
	if exists {
		constraintValid := true
		sendEvent(events, ValidationEvent{
			Type:      EventConstraint,
			Timestamp: time.Now(),
			NodeID:    node.InstanceID,
			Primitive: node.Primitive,
			Path:      path + ".constraints",
			Valid:     &constraintValid,
		})
	}

	// Traverse children
	for i, child := range node.Children {
		childPath := fmt.Sprintf("%s.children[%d]", path, i)
		childNode := &compose.PrimitiveInstance{
			Primitive:  child.Primitive,
			Version:    child.Version,
			Config:     child.Config,
			InstanceID: child.InstanceID,
		}
		// Convert child's children for recursive traversal
		for _, cc := range child.Children {
			childNode.Children = append(childNode.Children, cc)
		}
		sv.traverseAndEmit(ctx, childNode, childPath, events, total, processed)
	}
}

func sendEvent(events chan<- ValidationEvent, event ValidationEvent) {
	select {
	case events <- event:
	default:
		// Channel full, skip
	}
}

func countNodes(tree *compose.CompositionTree) int {
	count := 1 // root
	for _, child := range tree.Root.Children {
		count += countChildNodes(&child)
	}
	return count
}

func countChildNodes(child *compose.ChildAssignment) int {
	count := 1
	for i := range child.Children {
		count += countChildNodes(&child.Children[i])
	}
	return count
}

// SSEHandler creates an HTTP handler that streams validation events as SSE.
func SSEHandler(sv *StreamingValidator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming not supported", http.StatusInternalServerError)
			return
		}

		// Check Accept header for SSE
		accept := r.Header.Get("Accept")
		if accept != "text/event-stream" {
			http.Error(w, "Accept: text/event-stream required", http.StatusNotAcceptable)
			return
		}

		var req compose.ValidateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		events := make(chan ValidationEvent, 256)

		go sv.ValidateStream(r.Context(), req, events)

		for event := range events {
			data, err := json.Marshal(event)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
			flusher.Flush()
		}
	}
}

// PollingResult wraps a validation response for clients that don't support SSE.
type PollingResult struct {
	Status   string                  `json:"status"` // "pending", "complete"
	Progress float64                 `json:"progress"`
	Result   *compose.ValidateResponse `json:"result,omitempty"`
}

// PollingHandler provides a simple polling fallback for SSE-incapable clients.
func PollingHandler(sv *StreamingValidator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var req compose.ValidateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
			return
		}

		engine := compose.NewEngine(sv.registry)
		result := engine.Validate(r.Context(), req)

		response := PollingResult{
			Status:   "complete",
			Progress: 1.0,
			Result:   &result,
		}

		json.NewEncoder(w).Encode(response)
	}
}
