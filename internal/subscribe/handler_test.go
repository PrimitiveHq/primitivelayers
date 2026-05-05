package subscribe

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nonFlusherWriter implements http.ResponseWriter but NOT http.Flusher.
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

func (w *nonFlusherWriter) WriteHeader(code int) {
	w.code = code
}

func TestHandleSSE_Headers(t *testing.T) {
	hub := NewHub()
	router := Handler(hub)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest("GET", "/subscribe", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		defer close(done)
		router.ServeHTTP(w, req)
	}()

	// Give time for headers to be set
	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done

	assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))
	assert.Equal(t, "keep-alive", w.Header().Get("Connection"))
}

func TestHandleSSE_SubscriptionConfirmation(t *testing.T) {
	hub := NewHub()
	router := Handler(hub)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest("GET", "/subscribe", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		defer close(done)
		router.ServeHTTP(w, req)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done

	body := w.Body.String()
	assert.Contains(t, body, "event: subscribed")
	assert.Contains(t, body, "\"id\":")
}

func TestHandleSSE_EventForwarding(t *testing.T) {
	hub := NewHub()
	router := Handler(hub)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest("GET", "/subscribe", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		defer close(done)
		router.ServeHTTP(w, req)
	}()

	// Wait for subscription to be established
	time.Sleep(50 * time.Millisecond)

	hub.Publish(Event{
		Type:        EventPrimitiveAdded,
		PrimitiveID: "test-prim",
		Data:        map[string]string{"id": "test-prim"},
	})

	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done

	body := w.Body.String()
	assert.Contains(t, body, "event: primitive.added")
	assert.Contains(t, body, "test-prim")
}

func TestHandleSSE_ContextCancellation(t *testing.T) {
	hub := NewHub()
	router := Handler(hub)

	ctx, cancel := context.WithCancel(context.Background())

	req := httptest.NewRequest("GET", "/subscribe", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	// Subscriber count should increase then decrease
	assert.Equal(t, 0, hub.Count())

	done := make(chan struct{})
	go func() {
		defer close(done)
		router.ServeHTTP(w, req)
	}()

	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 1, hub.Count())

	cancel()
	<-done

	// After cancellation, subscriber should be cleaned up
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 0, hub.Count())
}

func TestHandleSSE_NonFlusher(t *testing.T) {
	hub := NewHub()
	router := Handler(hub)

	req := httptest.NewRequest("GET", "/subscribe", nil)
	w := &nonFlusherWriter{}

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.code)
}

func TestHandleSubscribePost_ValidFilter(t *testing.T) {
	hub := NewHub()
	router := Handler(hub)

	body := `{"event_types":["primitive.added"],"primitive_ids":["btn"]}`
	req := httptest.NewRequest("POST", "/subscribe", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp["subscription_id"])
	assert.NotNil(t, resp["filter"])
}

func TestHandleSubscribePost_InvalidJSON(t *testing.T) {
	hub := NewHub()
	router := Handler(hub)

	req := httptest.NewRequest("POST", "/subscribe", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleSubscribePost_OversizedBody(t *testing.T) {
	hub := NewHub()
	router := Handler(hub)

	// Create body larger than 64KB limit
	largeBody := `{"event_types":["` + strings.Repeat("x", 1<<17) + `"]}`
	req := httptest.NewRequest("POST", "/subscribe", strings.NewReader(largeBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleListSubscribers(t *testing.T) {
	hub := NewHub()

	// Add some subscribers
	hub.Subscribe(SubscriptionFilter{})
	hub.Subscribe(SubscriptionFilter{})

	router := Handler(hub)
	req := httptest.NewRequest("GET", "/subscribers", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, float64(2), resp["active_subscribers"])
}
