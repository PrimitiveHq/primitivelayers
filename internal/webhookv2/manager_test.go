package webhookv2

import (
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
