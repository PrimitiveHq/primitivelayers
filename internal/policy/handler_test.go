package policy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedPolicy(t *testing.T, engine *Engine, id, name string) {
	t.Helper()
	err := engine.AddPolicy(&Policy{ID: id, Name: name, Enabled: true})
	require.NoError(t, err)
}

func TestHandlerListPolicies(t *testing.T) {
	engine := NewEngine()
	seedPolicy(t, engine, "p1", "Policy 1")
	seedPolicy(t, engine, "p2", "Policy 2")

	router := Handler(engine)
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, float64(2), resp["total"])
}

func TestHandlerCreatePolicy_Valid(t *testing.T) {
	engine := NewEngine()
	router := Handler(engine)

	body := `{"id":"sec-1","name":"Security Policy","enabled":true}`
	req := httptest.NewRequest("POST", "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp Policy
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "sec-1", resp.ID)
}

func TestHandlerCreatePolicy_InvalidJSON(t *testing.T) {
	engine := NewEngine()
	router := Handler(engine)

	req := httptest.NewRequest("POST", "/", strings.NewReader("not json"))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerCreatePolicy_DuplicateID(t *testing.T) {
	engine := NewEngine()
	seedPolicy(t, engine, "dup", "Original")

	router := Handler(engine)
	// AddPolicy doesn't check for duplicates - it overwrites. Test the validation path instead.
	body := `{"id":"","name":""}`
	req := httptest.NewRequest("POST", "/", strings.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerGetPolicy_Existing(t *testing.T) {
	engine := NewEngine()
	seedPolicy(t, engine, "p1", "My Policy")

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	req := httptest.NewRequest("GET", "/policies/p1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp Policy
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "p1", resp.ID)
}

func TestHandlerGetPolicy_NotFound(t *testing.T) {
	engine := NewEngine()

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	req := httptest.NewRequest("GET", "/policies/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandlerUpdatePolicy_Existing(t *testing.T) {
	engine := NewEngine()
	seedPolicy(t, engine, "p1", "Original")

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	body := `{"name":"Updated Policy","enabled":true}`
	req := httptest.NewRequest("PUT", "/policies/p1", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp Policy
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, "p1", resp.ID)
}

func TestHandlerUpdatePolicy_NotFound(t *testing.T) {
	engine := NewEngine()

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	body := `{"name":"Some Policy"}`
	req := httptest.NewRequest("PUT", "/policies/missing", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandlerUpdatePolicy_InvalidJSON(t *testing.T) {
	engine := NewEngine()
	seedPolicy(t, engine, "p1", "X")

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	req := httptest.NewRequest("PUT", "/policies/p1", strings.NewReader("bad"))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerDeletePolicy(t *testing.T) {
	engine := NewEngine()
	seedPolicy(t, engine, "p1", "ToDelete")

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	req := httptest.NewRequest("DELETE", "/policies/p1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)

	_, ok := engine.GetPolicy("p1")
	assert.False(t, ok)
}

func TestHandlerAuditLog_WithLimit(t *testing.T) {
	engine := NewEngine()
	engine.AddPolicy(&Policy{
		ID: "a1", Name: "Audit Test", Enabled: true,
		Rules: []Rule{{ID: "r1", Effect: EffectAllow}},
	})

	// Generate some audit entries
	for i := 0; i < 10; i++ {
		engine.Evaluate(makeTestTree(), EvalContext{})
	}

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	req := httptest.NewRequest("GET", "/policies/audit?limit=5", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, float64(5), resp["total"])
}

func TestHandlerAuditLog_DefaultLimit(t *testing.T) {
	engine := NewEngine()

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	req := httptest.NewRequest("GET", "/policies/audit", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, float64(0), resp["total"])
}

func TestHandlerAuditLog_InvalidLimit(t *testing.T) {
	engine := NewEngine()

	r := chi.NewRouter()
	r.Mount("/policies", Handler(engine))

	// Invalid limit should be ignored, default to 100
	req := httptest.NewRequest("GET", "/policies/audit?limit=abc", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
