package observability

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMetrics_RecordValidation(t *testing.T) {
	m := NewMetrics()

	m.RecordValidation(true, 10*time.Millisecond)
	m.RecordValidation(false, 20*time.Millisecond)

	assert.Equal(t, int64(2), m.ValidationsTotal)
	assert.Equal(t, int64(1), m.ValidationsValid)
	assert.Equal(t, int64(1), m.ValidationsInvalid)
}

func TestMetrics_RecordRendering(t *testing.T) {
	m := NewMetrics()
	m.RecordRendering(5 * time.Millisecond)
	assert.Equal(t, int64(1), m.RenderingsTotal)
}

func TestMetrics_RecordPolicyEval(t *testing.T) {
	m := NewMetrics()
	m.RecordPolicyEval(false, 1*time.Millisecond)
	m.RecordPolicyEval(true, 2*time.Millisecond)
	assert.Equal(t, int64(2), m.PolicyEvalsTotal)
	assert.Equal(t, int64(1), m.PolicyDenials)
}

func TestMetrics_Cache(t *testing.T) {
	m := NewMetrics()
	m.RecordCacheHit()
	m.RecordCacheHit()
	m.RecordCacheMiss()
	assert.Equal(t, int64(2), m.CacheHits)
	assert.Equal(t, int64(1), m.CacheMisses)
}

func TestMetrics_Snapshot(t *testing.T) {
	m := NewMetrics()
	m.RecordValidation(true, 10*time.Millisecond)
	m.RecordRequest(5 * time.Millisecond)

	snap := m.Snapshot()
	assert.Equal(t, int64(1), snap["validations_total"])
	assert.Equal(t, int64(1), snap["requests_total"])
	assert.NotNil(t, snap["uptime_seconds"])
}

func TestMetrics_PrometheusFormat(t *testing.T) {
	m := NewMetrics()
	m.RecordValidation(true, 10*time.Millisecond)

	prom := m.PrometheusFormat()
	assert.Contains(t, prom, "pl_validations_total")
	assert.Contains(t, prom, "# HELP")
	assert.Contains(t, prom, "# TYPE")
	assert.Contains(t, prom, "counter")
}

func TestMetrics_Handler(t *testing.T) {
	m := NewMetrics()
	m.RecordValidation(true, 1*time.Millisecond)

	router := Handler(m, func() int { return 5 })

	// Test /metrics
	req := httptest.NewRequest("GET", "/metrics", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var result map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &result)
	assert.Equal(t, float64(1), result["validations_total"])

	// Test /prometheus
	req = httptest.NewRequest("GET", "/prometheus", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "pl_validations_total")

	// Test /health
	req = httptest.NewRequest("GET", "/health", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	json.Unmarshal(rec.Body.Bytes(), &result)
	assert.Equal(t, "ok", result["status"])
	assert.Equal(t, float64(5), result["primitives"])
}

func TestMetrics_Middleware(t *testing.T) {
	m := NewMetrics()
	handler := Middleware(m)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, int64(1), m.RequestsTotal)
}

func TestMetrics_Webhook(t *testing.T) {
	m := NewMetrics()
	m.RecordWebhookDelivery(true)
	m.RecordWebhookDelivery(false)
	assert.Equal(t, int64(2), m.WebhookDeliveries)
	assert.Equal(t, int64(1), m.WebhookFailures)
}
