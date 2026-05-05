package webhook

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleListTargets(t *testing.T) {
	mgr := NewManager("test-source")
	mgr.RegisterTarget(&WebhookTarget{URL: "https://a.com/hook", Enabled: true})
	mgr.RegisterTarget(&WebhookTarget{URL: "https://b.com/hook", Enabled: true})

	router := Handler(mgr)
	req := httptest.NewRequest("GET", "/targets", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, float64(2), resp["count"])
	targets := resp["targets"].([]interface{})
	assert.Len(t, targets, 2)
}

func TestHandleRegisterTarget_Valid(t *testing.T) {
	mgr := NewManager("test-source")
	router := Handler(mgr)

	body := `{"url":"https://example.com/webhook","enabled":true}`
	req := httptest.NewRequest("POST", "/targets", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "registered", resp["status"])
}

func TestHandleRegisterTarget_InvalidJSON(t *testing.T) {
	mgr := NewManager("test-source")
	router := Handler(mgr)

	req := httptest.NewRequest("POST", "/targets", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleRegisterTarget_MissingURL(t *testing.T) {
	mgr := NewManager("test-source")
	router := Handler(mgr)

	body := `{"enabled":true}`
	req := httptest.NewRequest("POST", "/targets", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Contains(t, resp["error"], "URL")
}

func TestHandleRemoveTarget(t *testing.T) {
	mgr := NewManager("test-source")
	target := &WebhookTarget{URL: "https://example.com/hook", Enabled: true}
	mgr.RegisterTarget(target)

	// Use chi context to inject URL param
	router := Handler(mgr)

	req := httptest.NewRequest("DELETE", "/targets/"+target.ID, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "removed", resp["status"])

	// Verify target was removed
	assert.Len(t, mgr.ListTargets(), 0)
}

func TestHandleRemoveTarget_WithChiRouter(t *testing.T) {
	mgr := NewManager("test-source")
	target := &WebhookTarget{URL: "https://example.com/hook", Enabled: true}
	mgr.RegisterTarget(target)

	// Wire through a chi router to verify URLParam works end-to-end
	r := chi.NewRouter()
	r.Mount("/webhooks", Handler(mgr))

	req := httptest.NewRequest("DELETE", "/webhooks/targets/"+target.ID, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Len(t, mgr.ListTargets(), 0)
}

func TestHandleGetHistory(t *testing.T) {
	mgr := NewManager("test-source")
	router := Handler(mgr)

	req := httptest.NewRequest("GET", "/history", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, float64(0), resp["count"])
}

func TestHandlerEndToEnd(t *testing.T) {
	mgr := NewManager("test-source")
	r := chi.NewRouter()
	r.Mount("/webhooks", Handler(mgr))

	// Register target
	body := `{"url":"https://example.com/hook","enabled":true}`
	req := httptest.NewRequest("POST", "/webhooks/targets", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// List targets
	req = httptest.NewRequest("GET", "/webhooks/targets", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, float64(1), resp["count"])

	// Use chi.URLParam context for delete
	target := mgr.ListTargets()[0]
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", target.ID)
	req = httptest.NewRequest("DELETE", "/webhooks/targets/"+target.ID, nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Len(t, mgr.ListTargets(), 0)
}
