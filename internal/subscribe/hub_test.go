package subscribe

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubscribeAndPublish(t *testing.T) {
	hub := NewHub()

	sub := hub.Subscribe(SubscriptionFilter{})
	defer hub.Unsubscribe(sub.ID)

	assert.Equal(t, 1, hub.Count())

	hub.Publish(Event{
		Type:        EventPrimitiveAdded,
		PrimitiveID: "metric-card",
	})

	select {
	case event := <-sub.Events:
		assert.Equal(t, EventPrimitiveAdded, event.Type)
		assert.Equal(t, "metric-card", event.PrimitiveID)
		assert.False(t, event.Timestamp.IsZero())
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for event")
	}
}

func TestFilterByEventType(t *testing.T) {
	hub := NewHub()

	sub := hub.Subscribe(SubscriptionFilter{
		EventTypes: []EventType{EventPrimitiveUpdated},
	})
	defer hub.Unsubscribe(sub.ID)

	// Should not match
	hub.Publish(Event{Type: EventPrimitiveAdded, PrimitiveID: "a"})
	// Should match
	hub.Publish(Event{Type: EventPrimitiveUpdated, PrimitiveID: "b"})

	select {
	case event := <-sub.Events:
		assert.Equal(t, "b", event.PrimitiveID)
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}

	// Verify no more events
	select {
	case <-sub.Events:
		t.Fatal("unexpected event")
	case <-time.After(50 * time.Millisecond):
		// ok
	}
}

func TestFilterByPrimitiveID(t *testing.T) {
	hub := NewHub()

	sub := hub.Subscribe(SubscriptionFilter{
		PrimitiveIDs: []string{"metric-card"},
	})
	defer hub.Unsubscribe(sub.ID)

	hub.Publish(Event{Type: EventPrimitiveAdded, PrimitiveID: "other"})
	hub.Publish(Event{Type: EventPrimitiveAdded, PrimitiveID: "metric-card"})

	select {
	case event := <-sub.Events:
		assert.Equal(t, "metric-card", event.PrimitiveID)
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestUnsubscribe(t *testing.T) {
	hub := NewHub()
	sub := hub.Subscribe(SubscriptionFilter{})
	assert.Equal(t, 1, hub.Count())

	hub.Unsubscribe(sub.ID)
	assert.Equal(t, 0, hub.Count())
}

func TestMultipleSubscribers(t *testing.T) {
	hub := NewHub()

	sub1 := hub.Subscribe(SubscriptionFilter{})
	sub2 := hub.Subscribe(SubscriptionFilter{})
	defer hub.Unsubscribe(sub1.ID)
	defer hub.Unsubscribe(sub2.ID)

	hub.Publish(Event{Type: EventPrimitiveAdded, PrimitiveID: "test"})

	for _, sub := range []*Subscriber{sub1, sub2} {
		select {
		case event := <-sub.Events:
			assert.Equal(t, "test", event.PrimitiveID)
		case <-time.After(time.Second):
			t.Fatal("timeout")
		}
	}
}

func TestAutoHealPatch(t *testing.T) {
	hub := NewHub()
	sub := hub.Subscribe(SubscriptionFilter{AutoHeal: true})
	defer hub.Unsubscribe(sub.ID)

	hub.Publish(Event{
		Type:        EventPrimitiveUpdated,
		PrimitiveID: "metric-card",
		Patch: &HealPatch{
			Action:      "update_version",
			PrimitiveID: "metric-card",
			Reason:      "non-breaking update to v1.1.0",
			Suggestion:  map[string]string{"version": "1.1.0"},
		},
	})

	select {
	case event := <-sub.Events:
		require.NotNil(t, event.Patch)
		assert.Equal(t, "update_version", event.Patch.Action)
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestMatchesFilter(t *testing.T) {
	tests := []struct {
		name     string
		event    Event
		filter   SubscriptionFilter
		expected bool
	}{
		{
			name:     "empty filter matches all",
			event:    Event{Type: EventPrimitiveAdded},
			filter:   SubscriptionFilter{},
			expected: true,
		},
		{
			name:     "type filter match",
			event:    Event{Type: EventPrimitiveAdded},
			filter:   SubscriptionFilter{EventTypes: []EventType{EventPrimitiveAdded}},
			expected: true,
		},
		{
			name:     "type filter no match",
			event:    Event{Type: EventPrimitiveRemoved},
			filter:   SubscriptionFilter{EventTypes: []EventType{EventPrimitiveAdded}},
			expected: false,
		},
		{
			name:     "primitive filter match",
			event:    Event{Type: EventPrimitiveAdded, PrimitiveID: "card"},
			filter:   SubscriptionFilter{PrimitiveIDs: []string{"card"}},
			expected: true,
		},
		{
			name:     "primitive filter no match",
			event:    Event{Type: EventPrimitiveAdded, PrimitiveID: "grid"},
			filter:   SubscriptionFilter{PrimitiveIDs: []string{"card"}},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, matchesFilter(tc.event, tc.filter))
		})
	}
}
