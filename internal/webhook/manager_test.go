package webhook

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/subscribe"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManager_RegisterAndList(t *testing.T) {
	mgr := NewManager("test-source")

	target := &WebhookTarget{
		URL:     "https://example.com/webhook",
		Enabled: true,
	}
	require.NoError(t, mgr.RegisterTarget(target))
	assert.NotEmpty(t, target.ID)

	targets := mgr.ListTargets()
	assert.Len(t, targets, 1)

	mgr.RemoveTarget(target.ID)
	targets = mgr.ListTargets()
	assert.Len(t, targets, 0)
}

func TestManager_RegisterValidation(t *testing.T) {
	mgr := NewManager("test")
	assert.Error(t, mgr.RegisterTarget(&WebhookTarget{}))
}

func TestManager_Deliver(t *testing.T) {
	var received int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&received, 1)
		assert.Equal(t, "application/cloudevents+json", r.Header.Get("Content-Type"))
		assert.NotEmpty(t, r.Header.Get("Ce-Id"))

		var ce CloudEvent
		json.NewDecoder(r.Body).Decode(&ce)
		assert.Equal(t, "1.0", ce.SpecVersion)

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	mgr := NewManager("test-source")
	mgr.RegisterTarget(&WebhookTarget{
		URL:     server.URL,
		Enabled: true,
	})

	event := subscribe.Event{
		Type:      subscribe.EventPrimitiveAdded,
		Timestamp: time.Now().UTC(),
		Data:      map[string]string{"primitive_id": "button"},
	}

	mgr.Deliver(event)
	time.Sleep(500 * time.Millisecond)

	assert.Equal(t, int32(1), atomic.LoadInt32(&received))
}

func TestManager_SignatureVerification(t *testing.T) {
	secret := "test-secret-key"

	var receivedSig string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSig = r.Header.Get("X-PL-Signature")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	mgr := NewManager("test")
	mgr.RegisterTarget(&WebhookTarget{
		URL:     server.URL,
		Secret:  secret,
		Enabled: true,
	})

	mgr.Deliver(subscribe.Event{
		Type:      subscribe.EventPrimitiveAdded,
		Timestamp: time.Now().UTC(),
	})
	time.Sleep(500 * time.Millisecond)

	assert.NotEmpty(t, receivedSig)
	assert.True(t, len(receivedSig) > 7) // "sha256=" prefix + hash
}

func TestVerifySignature(t *testing.T) {
	payload := []byte(`{"test":"data"}`)
	secret := "my-secret"

	sig := "sha256=" + computeHMAC(payload, secret)
	assert.True(t, VerifySignature(payload, sig, secret))
	assert.False(t, VerifySignature(payload, "sha256=invalid", secret))
}

func TestManager_History(t *testing.T) {
	mgr := NewManager("test")
	history := mgr.GetHistory(10)
	assert.Len(t, history, 0)
}

func TestManager_EventFiltering(t *testing.T) {
	var received int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&received, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	mgr := NewManager("test")
	mgr.RegisterTarget(&WebhookTarget{
		URL:        server.URL,
		Enabled:    true,
		EventTypes: []string{"primitive.added"},
	})

	// Should not trigger (wrong event type)
	mgr.Deliver(subscribe.Event{
		Type:      subscribe.EventPrimitiveRemoved,
		Timestamp: time.Now().UTC(),
	})
	time.Sleep(200 * time.Millisecond)
	assert.Equal(t, int32(0), atomic.LoadInt32(&received))

	// Should trigger
	mgr.Deliver(subscribe.Event{
		Type:      subscribe.EventPrimitiveAdded,
		Timestamp: time.Now().UTC(),
	})
	time.Sleep(200 * time.Millisecond)
	assert.Equal(t, int32(1), atomic.LoadInt32(&received))
}

func TestManager_ConnectToHub(t *testing.T) {
	var received int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&received, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	mgr := NewManager("test-source")
	mgr.RegisterTarget(&WebhookTarget{
		URL:     server.URL,
		Enabled: true,
	})

	hub := subscribe.NewHub()
	mgr.ConnectToHub(hub)

	hub.Publish(subscribe.Event{
		Type:      subscribe.EventPrimitiveAdded,
		Timestamp: time.Now().UTC(),
		Data:      map[string]string{"id": "btn"},
	})

	time.Sleep(500 * time.Millisecond)
	assert.GreaterOrEqual(t, atomic.LoadInt32(&received), int32(1))

	mgr.Stop()
}

func TestManager_Stop(t *testing.T) {
	mgr := NewManager("test-source")
	hub := subscribe.NewHub()
	mgr.ConnectToHub(hub)

	assert.Equal(t, 1, hub.Count())

	mgr.Stop()
	time.Sleep(100 * time.Millisecond)

	assert.Equal(t, 0, hub.Count())
}

func TestComputeBackoffDelay(t *testing.T) {
	tests := []struct {
		attempt  int
		expected time.Duration
	}{
		{0, 1 * time.Second},
		{1, 2 * time.Second},
		{2, 4 * time.Second},
		{3, 8 * time.Second},
		{6, 60 * time.Second}, // 2^6=64s capped to 60s
		{10, 60 * time.Second},
	}

	for _, tc := range tests {
		delay := computeBackoffDelay(tc.attempt)
		assert.Equal(t, tc.expected, delay, "attempt %d", tc.attempt)
	}
}
