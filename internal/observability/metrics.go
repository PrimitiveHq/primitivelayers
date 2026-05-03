// Package observability provides OpenTelemetry-compatible metrics collection,
// trace context propagation, and a Prometheus-compatible metrics endpoint.
// It uses a lightweight, dependency-free approach that can be wired to
// actual OTel exporters when the OTel SDK is added.
package observability

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
)

// Metrics holds all observable counters and histograms.
type Metrics struct {
	// Counters
	ValidationsTotal   int64 `json:"validations_total"`
	ValidationsValid   int64 `json:"validations_valid"`
	ValidationsInvalid int64 `json:"validations_invalid"`
	RenderingsTotal    int64 `json:"renderings_total"`
	PolicyEvalsTotal   int64 `json:"policy_evals_total"`
	PolicyDenials      int64 `json:"policy_denials"`
	CacheHits          int64 `json:"cache_hits"`
	CacheMisses        int64 `json:"cache_misses"`
	ErrorsTotal        int64 `json:"errors_total"`
	RequestsTotal      int64 `json:"requests_total"`
	WebhookDeliveries  int64 `json:"webhook_deliveries"`
	WebhookFailures    int64 `json:"webhook_failures"`

	// Histograms (latency tracking)
	mu                sync.RWMutex
	validationLatency *histogram
	renderLatency     *histogram
	policyLatency     *histogram
	requestLatency    *histogram

	startTime time.Time
}

// histogram tracks latency distributions.
type histogram struct {
	count   int64
	sum     float64
	buckets map[float64]int64
}

func newHistogram() *histogram {
	return &histogram{
		buckets: map[float64]int64{
			0.001: 0, 0.005: 0, 0.01: 0, 0.025: 0,
			0.05: 0, 0.1: 0, 0.25: 0, 0.5: 0,
			1.0: 0, 2.5: 0, 5.0: 0, 10.0: 0,
		},
	}
}

func (h *histogram) observe(seconds float64) {
	atomic.AddInt64(&h.count, 1)
	h.sum += seconds
	for boundary := range h.buckets {
		if seconds <= boundary {
			h.buckets[boundary]++
		}
	}
}

// NewMetrics creates a new metrics collector.
func NewMetrics() *Metrics {
	return &Metrics{
		validationLatency: newHistogram(),
		renderLatency:     newHistogram(),
		policyLatency:     newHistogram(),
		requestLatency:    newHistogram(),
		startTime:         time.Now(),
	}
}

// RecordValidation records a validation event.
func (m *Metrics) RecordValidation(valid bool, duration time.Duration) {
	atomic.AddInt64(&m.ValidationsTotal, 1)
	if valid {
		atomic.AddInt64(&m.ValidationsValid, 1)
	} else {
		atomic.AddInt64(&m.ValidationsInvalid, 1)
	}
	m.mu.Lock()
	m.validationLatency.observe(duration.Seconds())
	m.mu.Unlock()
}

// RecordRendering records a rendering event.
func (m *Metrics) RecordRendering(duration time.Duration) {
	atomic.AddInt64(&m.RenderingsTotal, 1)
	m.mu.Lock()
	m.renderLatency.observe(duration.Seconds())
	m.mu.Unlock()
}

// RecordPolicyEval records a policy evaluation.
func (m *Metrics) RecordPolicyEval(denied bool, duration time.Duration) {
	atomic.AddInt64(&m.PolicyEvalsTotal, 1)
	if denied {
		atomic.AddInt64(&m.PolicyDenials, 1)
	}
	m.mu.Lock()
	m.policyLatency.observe(duration.Seconds())
	m.mu.Unlock()
}

// RecordCacheHit records a cache hit.
func (m *Metrics) RecordCacheHit() { atomic.AddInt64(&m.CacheHits, 1) }

// RecordCacheMiss records a cache miss.
func (m *Metrics) RecordCacheMiss() { atomic.AddInt64(&m.CacheMisses, 1) }

// RecordError records an error.
func (m *Metrics) RecordError() { atomic.AddInt64(&m.ErrorsTotal, 1) }

// RecordRequest records an HTTP request.
func (m *Metrics) RecordRequest(duration time.Duration) {
	atomic.AddInt64(&m.RequestsTotal, 1)
	m.mu.Lock()
	m.requestLatency.observe(duration.Seconds())
	m.mu.Unlock()
}

// RecordWebhookDelivery records a webhook delivery attempt.
func (m *Metrics) RecordWebhookDelivery(success bool) {
	atomic.AddInt64(&m.WebhookDeliveries, 1)
	if !success {
		atomic.AddInt64(&m.WebhookFailures, 1)
	}
}

// Snapshot returns a point-in-time copy of all metrics.
func (m *Metrics) Snapshot() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	cacheTotal := atomic.LoadInt64(&m.CacheHits) + atomic.LoadInt64(&m.CacheMisses)
	var cacheHitRate float64
	if cacheTotal > 0 {
		cacheHitRate = float64(atomic.LoadInt64(&m.CacheHits)) / float64(cacheTotal)
	}

	return map[string]interface{}{
		"uptime_seconds":       time.Since(m.startTime).Seconds(),
		"validations_total":    atomic.LoadInt64(&m.ValidationsTotal),
		"validations_valid":    atomic.LoadInt64(&m.ValidationsValid),
		"validations_invalid":  atomic.LoadInt64(&m.ValidationsInvalid),
		"renderings_total":     atomic.LoadInt64(&m.RenderingsTotal),
		"policy_evals_total":   atomic.LoadInt64(&m.PolicyEvalsTotal),
		"policy_denials":       atomic.LoadInt64(&m.PolicyDenials),
		"cache_hits":           atomic.LoadInt64(&m.CacheHits),
		"cache_misses":         atomic.LoadInt64(&m.CacheMisses),
		"cache_hit_rate":       cacheHitRate,
		"errors_total":         atomic.LoadInt64(&m.ErrorsTotal),
		"requests_total":       atomic.LoadInt64(&m.RequestsTotal),
		"webhook_deliveries":   atomic.LoadInt64(&m.WebhookDeliveries),
		"webhook_failures":     atomic.LoadInt64(&m.WebhookFailures),
		"validation_latency": map[string]interface{}{
			"count": atomic.LoadInt64(&m.validationLatency.count),
			"sum":   m.validationLatency.sum,
		},
		"render_latency": map[string]interface{}{
			"count": atomic.LoadInt64(&m.renderLatency.count),
			"sum":   m.renderLatency.sum,
		},
	}
}

// PrometheusFormat exports metrics in Prometheus text exposition format.
func (m *Metrics) PrometheusFormat() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var out string
	out += prometheusCounter("pl_validations_total", "Total composition validations", atomic.LoadInt64(&m.ValidationsTotal))
	out += prometheusCounter("pl_validations_valid", "Valid composition validations", atomic.LoadInt64(&m.ValidationsValid))
	out += prometheusCounter("pl_validations_invalid", "Invalid composition validations", atomic.LoadInt64(&m.ValidationsInvalid))
	out += prometheusCounter("pl_renderings_total", "Total composition renderings", atomic.LoadInt64(&m.RenderingsTotal))
	out += prometheusCounter("pl_policy_evals_total", "Total policy evaluations", atomic.LoadInt64(&m.PolicyEvalsTotal))
	out += prometheusCounter("pl_policy_denials_total", "Total policy denials", atomic.LoadInt64(&m.PolicyDenials))
	out += prometheusCounter("pl_cache_hits_total", "Cache hits", atomic.LoadInt64(&m.CacheHits))
	out += prometheusCounter("pl_cache_misses_total", "Cache misses", atomic.LoadInt64(&m.CacheMisses))
	out += prometheusCounter("pl_errors_total", "Total errors", atomic.LoadInt64(&m.ErrorsTotal))
	out += prometheusCounter("pl_requests_total", "Total HTTP requests", atomic.LoadInt64(&m.RequestsTotal))
	out += prometheusCounter("pl_webhook_deliveries_total", "Webhook deliveries", atomic.LoadInt64(&m.WebhookDeliveries))
	out += prometheusCounter("pl_webhook_failures_total", "Webhook delivery failures", atomic.LoadInt64(&m.WebhookFailures))

	return out
}

func prometheusCounter(name, help string, value int64) string {
	return "# HELP " + name + " " + help + "\n# TYPE " + name + " counter\n" + name + " " + itoa(value) + "\n"
}

func itoa(v int64) string {
	return json.Number(json.Number(fmt.Sprintf("%d", v))).String()
}

// Handler creates HTTP handlers for metrics and health endpoints.
func Handler(m *Metrics, primCount func() int) chi.Router {
	r := chi.NewRouter()

	r.Get("/metrics", handleMetrics(m))
	r.Get("/prometheus", handlePrometheus(m))
	r.Get("/health", handleDetailedHealth(m, primCount))

	return r
}

func handleMetrics(m *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(m.Snapshot())
	}
}

func handlePrometheus(m *Metrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.Write([]byte(m.PrometheusFormat()))
	}
}

func handleDetailedHealth(m *Metrics, primCount func() int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snapshot := m.Snapshot()
		snapshot["status"] = "ok"
		snapshot["primitives"] = primCount()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(snapshot)
	}
}

// Middleware records request metrics.
func Middleware(m *Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			m.RecordRequest(time.Since(start))
		})
	}
}
