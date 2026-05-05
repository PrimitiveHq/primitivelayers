package streaming

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRegistry() *primitives.Registry {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "layout"},
		Schema: primitives.PrimitiveSchema{
			Slots: []primitives.SlotDeclaration{{Name: "content"}},
		},
	})
	reg.Register(&primitives.Primitive{
		ID:      "card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display"},
	})
	return reg
}

func TestNewStreamingValidator(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	assert.NotNil(t, sv)
}

func TestValidateStream_EmitsEvents(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
			Children: []compose.ChildAssignment{
				{Slot: "content", Primitive: "card", InstanceID: "card-1"},
			},
		},
	}

	events := make(chan ValidationEvent, 100)
	go sv.ValidateStream(context.Background(), compose.ValidateRequest{Composition: tree}, events)

	var collected []ValidationEvent
	for e := range events {
		collected = append(collected, e)
	}

	assert.True(t, len(collected) >= 3, "Expected at least 3 events, got %d", len(collected))

	// Should start with validation:start
	assert.Equal(t, EventStart, collected[0].Type)

	// Should end with validation:complete
	last := collected[len(collected)-1]
	assert.Equal(t, EventComplete, last.Type)
	assert.NotNil(t, last.Valid)
}

func TestValidateStream_Progress(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
		},
	}

	events := make(chan ValidationEvent, 100)
	go sv.ValidateStream(context.Background(), compose.ValidateRequest{Composition: tree}, events)

	var lastProgress float64
	for e := range events {
		if e.Progress > 0 {
			lastProgress = e.Progress
		}
	}

	assert.Equal(t, 1.0, lastProgress)
}

func TestValidateStream_Cancellation(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	events := make(chan ValidationEvent, 100)
	go sv.ValidateStream(ctx, compose.ValidateRequest{
		Composition: compose.CompositionTree{
			Root: compose.PrimitiveInstance{Primitive: "grid"},
		},
	}, events)

	var collected []ValidationEvent
	for e := range events {
		collected = append(collected, e)
	}

	// Should still get start and complete events
	assert.True(t, len(collected) >= 1)
}

func TestValidateStream_WithDataPipes(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
			Children: []compose.ChildAssignment{
				{Slot: "content", Primitive: "card", InstanceID: "card-1"},
			},
		},
		DataPipes: []compose.DataPipe{
			{
				From: compose.PipeEndpoint{InstanceID: "card-1", Port: "output"},
				To:   compose.PipeEndpoint{InstanceID: "grid-1", Port: "input"},
			},
		},
	}

	events := make(chan ValidationEvent, 100)
	go sv.ValidateStream(context.Background(), compose.ValidateRequest{Composition: tree}, events)

	pipeChecked := false
	for e := range events {
		if e.Type == EventPipeChecked {
			pipeChecked = true
		}
	}
	assert.True(t, pipeChecked)
}

func TestCountNodes(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "grid",
			Children: []compose.ChildAssignment{
				{Primitive: "card"},
				{Primitive: "card", Children: []compose.ChildAssignment{
					{Primitive: "button"},
				}},
			},
		},
	}
	assert.Equal(t, 4, countNodes(tree))
}

// --- HTTP handler tests ---

func validSSERequestBody(t *testing.T) string {
	t.Helper()
	req := compose.ValidateRequest{
		Composition: compose.CompositionTree{
			Root: compose.PrimitiveInstance{
				Primitive:  "grid",
				InstanceID: "grid-1",
				Children: []compose.ChildAssignment{
					{Slot: "content", Primitive: "card", InstanceID: "card-1"},
				},
			},
		},
	}
	b, err := json.Marshal(req)
	require.NoError(t, err)
	return string(b)
}

func TestSSEHandler_MissingAcceptHeader(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	handler := SSEHandler(sv)

	req := httptest.NewRequest("POST", "/stream", strings.NewReader(validSSERequestBody(t)))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotAcceptable, w.Code)
}

func TestSSEHandler_InvalidBody(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	handler := SSEHandler(sv)

	req := httptest.NewRequest("POST", "/stream", strings.NewReader("not json"))
	req.Header.Set("Accept", "text/event-stream")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

type nonFlusherWriter struct {
	code   int
	header http.Header
	body   []byte
}

func (w *nonFlusherWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}
func (w *nonFlusherWriter) Write(b []byte) (int, error) {
	w.body = append(w.body, b...)
	return len(b), nil
}
func (w *nonFlusherWriter) WriteHeader(code int) { w.code = code }

func TestSSEHandler_NonFlusher(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	handler := SSEHandler(sv)

	req := httptest.NewRequest("POST", "/stream", strings.NewReader(validSSERequestBody(t)))
	req.Header.Set("Accept", "text/event-stream")
	w := &nonFlusherWriter{}
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.code)
}

func TestSSEHandler_ValidRequest(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	handler := SSEHandler(sv)

	req := httptest.NewRequest("POST", "/stream", strings.NewReader(validSSERequestBody(t)))
	req.Header.Set("Accept", "text/event-stream")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))

	body := w.Body.String()
	assert.Contains(t, body, "event: validation:start")
	assert.Contains(t, body, "event: validation:complete")
	assert.Contains(t, body, "data: ")
}

func TestSSEHandler_UnknownPrimitive(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	handler := SSEHandler(sv)

	reqBody := compose.ValidateRequest{
		Composition: compose.CompositionTree{
			Root: compose.PrimitiveInstance{
				Primitive:  "nonexistent",
				InstanceID: "x-1",
			},
		},
	}
	b, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/stream", strings.NewReader(string(b)))
	req.Header.Set("Accept", "text/event-stream")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	body := w.Body.String()
	// Node should be validated as invalid
	assert.Contains(t, body, "event: node:validated")
	assert.Contains(t, body, "event: validation:complete")
}

func TestPollingHandler_ValidRequest(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	handler := PollingHandler(sv)

	req := httptest.NewRequest("POST", "/poll", strings.NewReader(validSSERequestBody(t)))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var resp PollingResult
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "complete", resp.Status)
	assert.Equal(t, 1.0, resp.Progress)
	assert.NotNil(t, resp.Result)
}

func TestPollingHandler_InvalidBody(t *testing.T) {
	reg := setupTestRegistry()
	sv := NewStreamingValidator(reg)
	handler := PollingHandler(sv)

	req := httptest.NewRequest("POST", "/poll", strings.NewReader("bad json"))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
