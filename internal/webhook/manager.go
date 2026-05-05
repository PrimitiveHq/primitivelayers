// Package webhook implements outbound event delivery via HTTP webhooks with
// CloudEvents format, retry with exponential backoff, and HMAC signature
// verification.
package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/primitivelayers/primitivelayers/internal/subscribe"
)

// WebhookTarget defines an HTTP endpoint to receive events.
type WebhookTarget struct {
	ID          string      `json:"id"`
	URL         string      `json:"url"`
	Secret      string      `json:"secret,omitempty"`
	EventTypes  []string    `json:"event_types,omitempty"`
	Enabled     bool        `json:"enabled"`
	MaxRetries  int         `json:"max_retries"`
	TimeoutSecs int         `json:"timeout_secs"`
	CreatedAt   time.Time   `json:"created_at"`
}

// DeliveryResult records the result of a webhook delivery attempt.
type DeliveryResult struct {
	ID         string    `json:"id"`
	TargetID   string    `json:"target_id"`
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	StatusCode int       `json:"status_code"`
	Success    bool      `json:"success"`
	Error      string    `json:"error,omitempty"`
	Attempt    int       `json:"attempt"`
	Timestamp  time.Time `json:"timestamp"`
	Duration   time.Duration `json:"duration"`
}

// CloudEvent represents a CloudEvents-formatted payload.
type CloudEvent struct {
	SpecVersion string      `json:"specversion"`
	ID          string      `json:"id"`
	Source      string      `json:"source"`
	Type        string      `json:"type"`
	Subject     string      `json:"subject,omitempty"`
	Time        time.Time   `json:"time"`
	DataContentType string  `json:"datacontenttype"`
	Data        interface{} `json:"data"`
}

// Manager manages webhook targets and event delivery.
type Manager struct {
	mu       sync.RWMutex
	targets  map[string]*WebhookTarget
	history  []DeliveryResult
	client   *http.Client
	source   string
	maxHist  int
	stopCh   chan struct{}
}

// NewManager creates a new webhook manager.
func NewManager(source string) *Manager {
	return &Manager{
		targets: make(map[string]*WebhookTarget),
		client:  &http.Client{Timeout: 30 * time.Second},
		source:  source,
		maxHist: 1000,
		stopCh:  make(chan struct{}),
	}
}

// RegisterTarget adds a webhook target.
func (m *Manager) RegisterTarget(target *WebhookTarget) error {
	if target.URL == "" {
		return fmt.Errorf("webhook URL is required")
	}
	if target.ID == "" {
		target.ID = "wh_" + uuid.New().String()[:8]
	}
	if target.MaxRetries <= 0 {
		target.MaxRetries = 3
	}
	if target.TimeoutSecs <= 0 {
		target.TimeoutSecs = 30
	}
	target.CreatedAt = time.Now().UTC()

	m.mu.Lock()
	defer m.mu.Unlock()
	m.targets[target.ID] = target
	return nil
}

// RemoveTarget removes a webhook target.
func (m *Manager) RemoveTarget(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.targets, id)
}

// ListTargets returns all registered targets.
func (m *Manager) ListTargets() []*WebhookTarget {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]*WebhookTarget, 0, len(m.targets))
	for _, t := range m.targets {
		result = append(result, t)
	}
	return result
}

// GetHistory returns recent delivery results.
func (m *Manager) GetHistory(limit int) []DeliveryResult {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if limit <= 0 || limit > len(m.history) {
		limit = len(m.history)
	}
	start := len(m.history) - limit
	result := make([]DeliveryResult, limit)
	copy(result, m.history[start:])
	return result
}

// Deliver sends an event to all matching webhook targets.
func (m *Manager) Deliver(event subscribe.Event) {
	m.mu.RLock()
	targets := make([]*WebhookTarget, 0)
	for _, t := range m.targets {
		if !t.Enabled {
			continue
		}
		if len(t.EventTypes) > 0 {
			matched := false
			for _, et := range t.EventTypes {
				if et == string(event.Type) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		targets = append(targets, t)
	}
	m.mu.RUnlock()

	// Build CloudEvent
	ce := CloudEvent{
		SpecVersion:     "1.0",
		ID:              uuid.New().String(),
		Source:          m.source,
		Type:           string(event.Type),
		Subject:        event.PrimitiveID,
		Time:           event.Timestamp,
		DataContentType: "application/json",
		Data:           event.Data,
	}

	for _, target := range targets {
		go m.deliverToTarget(target, ce)
	}
}

func (m *Manager) deliverToTarget(target *WebhookTarget, ce CloudEvent) {
	payload, _ := json.Marshal(ce)

	for attempt := 1; attempt <= target.MaxRetries; attempt++ {
		start := time.Now()

		req, err := http.NewRequest("POST", target.URL, bytes.NewReader(payload))
		if err != nil {
			m.recordDelivery(target.ID, ce.ID, ce.Type, 0, false, err.Error(), attempt, time.Since(start))
			return
		}

		req.Header.Set("Content-Type", "application/cloudevents+json")
		req.Header.Set("Ce-Id", ce.ID)
		req.Header.Set("Ce-Type", ce.Type)
		req.Header.Set("Ce-Source", ce.Source)
		req.Header.Set("Ce-Specversion", "1.0")

		// HMAC signature
		if target.Secret != "" {
			sig := computeHMAC(payload, target.Secret)
			req.Header.Set("X-PL-Signature", "sha256="+sig)
		}

		resp, err := m.client.Do(req)
		duration := time.Since(start)

		if err != nil {
			m.recordDelivery(target.ID, ce.ID, ce.Type, 0, false, err.Error(), attempt, duration)
			backoff(attempt)
			continue
		}

		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		success := resp.StatusCode >= 200 && resp.StatusCode < 300
		errMsg := ""
		if !success {
			errMsg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}

		m.recordDelivery(target.ID, ce.ID, ce.Type, resp.StatusCode, success, errMsg, attempt, duration)

		if success {
			return
		}

		// Don't retry on 4xx (client errors)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return
		}

		backoff(attempt)
	}
}

func (m *Manager) recordDelivery(targetID, eventID, eventType string, statusCode int, success bool, errMsg string, attempt int, duration time.Duration) {
	result := DeliveryResult{
		ID:         uuid.New().String()[:8],
		TargetID:   targetID,
		EventID:    eventID,
		EventType:  eventType,
		StatusCode: statusCode,
		Success:    success,
		Error:      errMsg,
		Attempt:    attempt,
		Timestamp:  time.Now().UTC(),
		Duration:   duration,
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.history = append(m.history, result)
	if len(m.history) > m.maxHist {
		m.history = m.history[len(m.history)-m.maxHist:]
	}
}

// ConnectToHub subscribes to a subscription hub and delivers all events.
func (m *Manager) ConnectToHub(hub *subscribe.Hub) {
	sub := hub.Subscribe(subscribe.SubscriptionFilter{})
	go func() {
		for {
			select {
			case <-m.stopCh:
				hub.Unsubscribe(sub.ID)
				return
			case event := <-sub.Events:
				m.Deliver(event)
			case <-sub.Done():
				return
			}
		}
	}()
}

// Stop shuts down the webhook manager.
func (m *Manager) Stop() {
	close(m.stopCh)
}

func computeHMAC(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature validates a webhook signature against the payload.
func VerifySignature(payload []byte, signature, secret string) bool {
	expected := "sha256=" + computeHMAC(payload, secret)
	return hmac.Equal([]byte(expected), []byte(signature))
}

func backoff(attempt int) {
	time.Sleep(computeBackoffDelay(attempt))
}

func computeBackoffDelay(attempt int) time.Duration {
	delay := time.Duration(math.Pow(2, float64(attempt))) * time.Second
	if delay > 60*time.Second {
		delay = 60 * time.Second
	}
	return delay
}
