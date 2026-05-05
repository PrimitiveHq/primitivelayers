package webhookv2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/subscribe"
	"github.com/primitivelayers/primitivelayers/internal/webhook"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubscribeAndList(t *testing.T) {
	whMgr := webhook.NewManager("test")
	mgr := NewManager(whMgr)

	sub, err := mgr.Subscribe("target1", SubscriptionFilter{
		EventTypes: []string{"composition.validated"},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, sub.ID)

	subs := mgr.ListSubscriptions()
	assert.Len(t, subs, 1)
}

func TestSubscribeRequiresTarget(t *testing.T) {
	whMgr := webhook.NewManager("test")
	mgr := NewManager(whMgr)

	_, err := mgr.Subscribe("", SubscriptionFilter{})
	assert.Error(t, err)
}

func TestUnsubscribe(t *testing.T) {
	whMgr := webhook.NewManager("test")
	mgr := NewManager(whMgr)

	sub, _ := mgr.Subscribe("target1", SubscriptionFilter{})
	mgr.Unsubscribe(sub.ID)

	assert.Empty(t, mgr.ListSubscriptions())
}

func TestEventTypeFilter(t *testing.T) {
	event := subscribe.Event{
		Type:      subscribe.EventCompositionValid,
		Timestamp: time.Now(),
	}

	assert.True(t, matchesFilter(event, SubscriptionFilter{
		EventTypes: []string{"composition.validated"},
	}))

	assert.False(t, matchesFilter(event, SubscriptionFilter{
		EventTypes: []string{"primitive.added"},
	}))

	assert.True(t, matchesFilter(event, SubscriptionFilter{}))
}

func TestJSONPathFilter(t *testing.T) {
	event := subscribe.Event{
		Type:      subscribe.EventCompositionValid,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"composition_id": "comp_123",
			"status":         "valid",
		},
	}

	assert.True(t, matchesFilter(event, SubscriptionFilter{
		JSONPathExpr: "$.status",
	}))

	assert.False(t, matchesFilter(event, SubscriptionFilter{
		JSONPathExpr: "$.nonexistent",
	}))
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(3, 1)

	assert.True(t, rl.Allow())
	assert.True(t, rl.Allow())
	assert.True(t, rl.Allow())
	assert.False(t, rl.Allow()) // exhausted
}

func TestRegisterAdapter(t *testing.T) {
	whMgr := webhook.NewManager("test")
	mgr := NewManager(whMgr)

	mgr.RegisterAdapter(&EventBridgeAdapter{BusName: "test-bus"})
	mgr.RegisterAdapter(&PubSubAdapter{TopicID: "test-topic"})
	mgr.RegisterAdapter(&KafkaAdapter{Topic: "test-topic"})

	// Adapters should be registered without error
	assert.NotNil(t, mgr.adapters["eventbridge"])
	assert.NotNil(t, mgr.adapters["pubsub"])
	assert.NotNil(t, mgr.adapters["kafka"])
}

func TestDebouncer(t *testing.T) {
	d := NewDebouncer(50 * time.Millisecond)
	counter := 0

	d.Debounce("key1", func() { counter++ })
	d.Debounce("key1", func() { counter++ })
	d.Debounce("key1", func() { counter++ })

	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, 1, counter, "Debouncer should only fire once")
}

// mockAdapter tracks deliveries for testing
type mockAdapter struct {
	name      string
	delivered []webhook.CloudEvent
	mu        sync.Mutex
}

func (a *mockAdapter) Name() string { return a.name }
func (a *mockAdapter) Deliver(event webhook.CloudEvent) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.delivered = append(a.delivered, event)
	return nil
}
func (a *mockAdapter) deliveryCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.delivered)
}

func TestHandleEvent_MatchingSubscription(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	whMgr := webhook.NewManager("test-source")
	whMgr.RegisterTarget(&webhook.WebhookTarget{URL: srv.URL, Enabled: true})

	mgr := NewManager(whMgr)
	adapter := &mockAdapter{name: "test-adapter"}
	mgr.RegisterAdapter(adapter)

	mgr.Subscribe("target1", SubscriptionFilter{
		EventTypes: []string{"primitive.added"},
	})

	mgr.HandleEvent(subscribe.Event{
		Type:      subscribe.EventPrimitiveAdded,
		Timestamp: time.Now().UTC(),
		Data:      map[string]string{"id": "btn"},
	})

	time.Sleep(300 * time.Millisecond)
	assert.GreaterOrEqual(t, adapter.deliveryCount(), 1)
}

func TestHandleEvent_RateLimited(t *testing.T) {
	whMgr := webhook.NewManager("test")
	mgr := NewManager(whMgr)
	// Exhaust rate limiter tokens
	mgr.rateLimiter = NewRateLimiter(1, 0)
	mgr.rateLimiter.Allow() // consume the single token

	mgr.Subscribe("t1", SubscriptionFilter{})

	adapter := &mockAdapter{name: "test"}
	mgr.RegisterAdapter(adapter)

	mgr.HandleEvent(subscribe.Event{
		Type:      subscribe.EventPrimitiveAdded,
		Timestamp: time.Now().UTC(),
	})

	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, 0, adapter.deliveryCount(), "rate limited events should be dropped")
}

func TestHandleEvent_NoMatchingSubscription(t *testing.T) {
	whMgr := webhook.NewManager("test")
	mgr := NewManager(whMgr)

	adapter := &mockAdapter{name: "test"}
	mgr.RegisterAdapter(adapter)

	// Subscribe for only "primitive.added"
	mgr.Subscribe("t1", SubscriptionFilter{
		EventTypes: []string{"primitive.added"},
	})

	// Publish a different event type
	mgr.HandleEvent(subscribe.Event{
		Type:      subscribe.EventPrimitiveRemoved,
		Timestamp: time.Now().UTC(),
	})

	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, 0, adapter.deliveryCount())
}

func TestHandleEvent_NoSubscriptions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	whMgr := webhook.NewManager("test")
	whMgr.RegisterTarget(&webhook.WebhookTarget{URL: srv.URL, Enabled: true})

	mgr := NewManager(whMgr)
	adapter := &mockAdapter{name: "test"}
	mgr.RegisterAdapter(adapter)

	// No subscriptions — should deliver to all
	mgr.HandleEvent(subscribe.Event{
		Type:      subscribe.EventPrimitiveAdded,
		Timestamp: time.Now().UTC(),
		Data:      map[string]string{"id": "btn"},
	})

	time.Sleep(300 * time.Millisecond)
	assert.GreaterOrEqual(t, adapter.deliveryCount(), 1)
}

func TestHandleEvent_CloudEventFields(t *testing.T) {
	var receivedCE webhook.CloudEvent
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&receivedCE)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	whMgr := webhook.NewManager("test-source")
	whMgr.RegisterTarget(&webhook.WebhookTarget{URL: srv.URL, Enabled: true})

	mgr := NewManager(whMgr)

	now := time.Now().UTC()
	mgr.HandleEvent(subscribe.Event{
		Type:        subscribe.EventPrimitiveAdded,
		PrimitiveID: "my-btn",
		Timestamp:   now,
		Data:        map[string]string{"key": "val"},
	})

	time.Sleep(300 * time.Millisecond)
	assert.Equal(t, "1.0", receivedCE.SpecVersion)
	assert.NotEmpty(t, receivedCE.ID)
	assert.Equal(t, "primitive.added", receivedCE.Type)
}

func TestMatchJSONPath_NestedPath(t *testing.T) {
	data := map[string]interface{}{
		"outer": map[string]interface{}{
			"inner": "value",
		},
	}
	assert.True(t, matchJSONPath(data, "$.outer.inner"))
}

func TestMatchJSONPath_NonObjectData(t *testing.T) {
	assert.False(t, matchJSONPath("string data", "$.field"))
	assert.False(t, matchJSONPath(42, "$.field"))
}

func TestMatchJSONPath_MissingKey(t *testing.T) {
	data := map[string]interface{}{"a": "b"}
	assert.False(t, matchJSONPath(data, "$.nonexistent"))
}

func TestMatchJSONPath_NilData(t *testing.T) {
	assert.False(t, matchJSONPath(nil, "$.field"))
}
