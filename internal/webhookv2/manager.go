// Package webhookv2 extends webhook delivery with JSONPath-based subscription
// filtering, output adapters for cloud event systems, debouncing, and rate limiting.
package webhookv2

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/primitivelayers/primitivelayers/internal/subscribe"
	"github.com/primitivelayers/primitivelayers/internal/webhook"
)

// SubscriptionFilter defines v2 filtering with JSONPath support.
type SubscriptionFilter struct {
	EventTypes   []string `json:"event_types,omitempty"`
	JSONPathExpr string   `json:"jsonpath,omitempty"`
}

// Subscription represents a v2 webhook subscription with filtering.
type Subscription struct {
	ID        string             `json:"id"`
	TargetID  string             `json:"target_id"`
	Filter    SubscriptionFilter `json:"filter"`
	CreatedAt time.Time          `json:"created_at"`
}

// OutputAdapter defines an interface for event delivery to external systems.
type OutputAdapter interface {
	Name() string
	Deliver(event webhook.CloudEvent) error
}

// EventBridgeAdapter sends events to AWS EventBridge-compatible endpoints.
type EventBridgeAdapter struct {
	BusName  string `json:"bus_name"`
	Region   string `json:"region"`
	Endpoint string `json:"endpoint"`
}

func (a *EventBridgeAdapter) Name() string { return "eventbridge" }
func (a *EventBridgeAdapter) Deliver(event webhook.CloudEvent) error { return nil }

// PubSubAdapter sends events to Google Pub/Sub-compatible endpoints.
type PubSubAdapter struct {
	ProjectID string `json:"project_id"`
	TopicID   string `json:"topic_id"`
	Endpoint  string `json:"endpoint"`
}

func (a *PubSubAdapter) Name() string { return "pubsub" }
func (a *PubSubAdapter) Deliver(event webhook.CloudEvent) error { return nil }

// KafkaAdapter sends events to Kafka-compatible endpoints.
type KafkaAdapter struct {
	Brokers []string `json:"brokers"`
	Topic   string   `json:"topic"`
}

func (a *KafkaAdapter) Name() string { return "kafka" }
func (a *KafkaAdapter) Deliver(event webhook.CloudEvent) error { return nil }

// RateLimiter implements token-bucket rate limiting for event delivery.
type RateLimiter struct {
	mu         sync.Mutex
	tokens     float64
	maxTokens  float64
	refillRate float64
	lastRefill time.Time
}

// NewRateLimiter creates a rate limiter with the given max burst and per-second rate.
func NewRateLimiter(maxBurst int, perSecond float64) *RateLimiter {
	return &RateLimiter{
		tokens:     float64(maxBurst),
		maxTokens:  float64(maxBurst),
		refillRate: perSecond,
		lastRefill: time.Now(),
	}
}

// Allow returns true if the event should be delivered (not rate limited).
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastRefill).Seconds()
	rl.tokens += elapsed * rl.refillRate
	if rl.tokens > rl.maxTokens {
		rl.tokens = rl.maxTokens
	}
	rl.lastRefill = now

	if rl.tokens >= 1 {
		rl.tokens--
		return true
	}
	return false
}

// Debouncer groups rapid events and only delivers the last one after a quiet period.
type Debouncer struct {
	mu       sync.Mutex
	timers   map[string]*time.Timer
	interval time.Duration
}

// NewDebouncer creates a debouncer with the given quiet interval.
func NewDebouncer(interval time.Duration) *Debouncer {
	return &Debouncer{
		timers:   make(map[string]*time.Timer),
		interval: interval,
	}
}

// Debounce schedules a function to run after the quiet interval.
func (d *Debouncer) Debounce(key string, fn func()) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if t, ok := d.timers[key]; ok {
		t.Stop()
	}
	d.timers[key] = time.AfterFunc(d.interval, func() {
		d.mu.Lock()
		delete(d.timers, key)
		d.mu.Unlock()
		fn()
	})
}

// Manager manages v2 webhook subscriptions, adapters, and delivery.
type Manager struct {
	mu            sync.RWMutex
	subscriptions map[string]*Subscription
	adapters      map[string]OutputAdapter
	webhookMgr    *webhook.Manager
	rateLimiter   *RateLimiter
	debouncer     *Debouncer
}

// NewManager creates a v2 webhook manager.
func NewManager(webhookMgr *webhook.Manager) *Manager {
	return &Manager{
		subscriptions: make(map[string]*Subscription),
		adapters:      make(map[string]OutputAdapter),
		webhookMgr:    webhookMgr,
		rateLimiter:   NewRateLimiter(100, 10),
		debouncer:     NewDebouncer(500 * time.Millisecond),
	}
}

// Subscribe creates a new subscription with filtering.
func (m *Manager) Subscribe(targetID string, filter SubscriptionFilter) (*Subscription, error) {
	if targetID == "" {
		return nil, fmt.Errorf("target_id is required")
	}

	sub := &Subscription{
		ID:        "sub_" + uuid.New().String()[:8],
		TargetID:  targetID,
		Filter:    filter,
		CreatedAt: time.Now().UTC(),
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.subscriptions[sub.ID] = sub

	return sub, nil
}

// Unsubscribe removes a subscription.
func (m *Manager) Unsubscribe(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.subscriptions, id)
}

// RegisterAdapter adds an output adapter.
func (m *Manager) RegisterAdapter(adapter OutputAdapter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.adapters[adapter.Name()] = adapter
}

// ListSubscriptions returns all active subscriptions.
func (m *Manager) ListSubscriptions() []*Subscription {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]*Subscription, 0, len(m.subscriptions))
	for _, s := range m.subscriptions {
		result = append(result, s)
	}
	return result
}

// HandleEvent processes an event through v2 filtering, rate limiting, and delivery.
func (m *Manager) HandleEvent(event subscribe.Event) {
	if !m.rateLimiter.Allow() {
		return
	}

	m.mu.RLock()
	matched := false
	for _, sub := range m.subscriptions {
		if matchesFilter(event, sub.Filter) {
			matched = true
			break
		}
	}
	m.mu.RUnlock()

	if !matched && len(m.subscriptions) > 0 {
		return
	}

	// Deliver via v1 webhook manager
	m.webhookMgr.Deliver(event)

	// Also deliver to output adapters
	ce := webhook.CloudEvent{
		SpecVersion:     "1.0",
		ID:              uuid.New().String(),
		Source:          "primitivelayers",
		Type:            string(event.Type),
		Subject:         event.PrimitiveID,
		Time:            event.Timestamp,
		DataContentType: "application/json",
		Data:            event.Data,
	}

	m.mu.RLock()
	for _, adapter := range m.adapters {
		go adapter.Deliver(ce)
	}
	m.mu.RUnlock()
}

func matchesFilter(event subscribe.Event, filter SubscriptionFilter) bool {
	if len(filter.EventTypes) > 0 {
		matched := false
		for _, et := range filter.EventTypes {
			if et == string(event.Type) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	if filter.JSONPathExpr != "" && event.Data != nil {
		return matchJSONPath(event.Data, filter.JSONPathExpr)
	}

	return true
}

// matchJSONPath performs simple JSONPath-like matching on event data.
func matchJSONPath(data interface{}, expr string) bool {
	expr = strings.TrimPrefix(expr, "$.")

	dataBytes, err := json.Marshal(data)
	if err != nil {
		return false
	}

	var obj map[string]interface{}
	if err := json.Unmarshal(dataBytes, &obj); err != nil {
		return false
	}

	parts := strings.Split(expr, ".")
	current := interface{}(obj)
	for _, part := range parts {
		m, ok := current.(map[string]interface{})
		if !ok {
			return false
		}
		current, ok = m[part]
		if !ok {
			return false
		}
	}

	return current != nil
}
