package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestServer() (*Server, *primitives.Registry) {
	reg := primitives.NewRegistry()

	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.2.0",
		Kind:    primitives.KindUI,
		Intent: primitives.Intent{
			Primary:     "display-single-metric",
			Description: "Displays a single metric",
			Categories:  []string{"visualization", "metrics"},
		},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type":     "object",
				"required": []string{"metric"},
				"properties": map[string]interface{}{
					"metric": map[string]interface{}{"type": "string"},
					"format": map[string]interface{}{"type": "string", "enum": []string{"number", "currency"}},
				},
			},
		},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn:    []string{"layout-*", "dashboard-*"},
			MaxInstances: 20,
		},
		Metadata: &primitives.PrimitiveMetadata{
			DisplayName: "Metric Card",
			Tags:        []string{"dashboard", "metrics"},
			Author:      "PrimitiveLayers Core",
		},
	})

	reg.Register(&primitives.Primitive{
		ID:      "layout-grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "arrange-children-in-grid"},
		Constraints: &primitives.CompositionConstraints{
			CanContain:  []string{"*"},
			AllowedIn:   []string{"layout-*", "root"},
			MinChildren: 1,
		},
	})

	config := Config{
		AppName:        "TestApp",
		AppVersion:     "1.0.0",
		AppDescription: "A test application",
	}

	srv := New(config, reg)
	return srv, reg
}

func TestDiscoverEndpoint(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/discover", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp DiscoverResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	assert.Equal(t, "1.0.0", resp.ProtocolVersion)
	assert.Equal(t, "TestApp", resp.App.Name)
	assert.Equal(t, 2, resp.Primitives.Count)
	assert.Len(t, resp.Primitives.Summary, 2)
}

func TestListPrimitivesEndpoint(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotNil(t, resp["primitives"])
}

func TestListPrimitivesFilterByKind(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives?kind=ui", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	prims := resp["primitives"].([]interface{})
	assert.Len(t, prims, 1)
}

func TestGetPrimitiveEndpoint(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives/metric-card", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "metric-card", resp["id"])
	assert.NotNil(t, resp["_links"])
}

func TestGetPrimitiveNotFound(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives/nonexistent", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetConstraintsEndpoint(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/constraints", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestValidateCompositionEndpoint(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	body := map[string]interface{}{
		"composition": map[string]interface{}{
			"root": map[string]interface{}{
				"primitive": "layout-grid",
				"config":    map[string]interface{}{"columns": 2},
				"children": []map[string]interface{}{
					{
						"slot":      "default",
						"primitive": "metric-card",
						"config":    map[string]interface{}{"metric": "revenue"},
					},
				},
			},
			"data_pipes": []interface{}{},
		},
	}

	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/compose/validate", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, true, resp["valid"])
}

func TestHealthEndpoint(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "ok", resp["status"])
}

func TestListPrimitivesFilterByIntent(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives?intent=display-single-metric", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	prims := resp["primitives"].([]interface{})
	assert.Len(t, prims, 1)
}

func TestListPrimitivesPage0DefaultsTo1(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives?page=0", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, float64(1), resp["page"])
}

func TestListPrimitivesPerPage0DefaultsTo20(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives?per_page=0", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, float64(20), resp["per_page"])
}

func TestListPrimitivesHighPageReturnsCorrectTotal(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives?page=999", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	// Page is clamped to totalPages, total is still 2
	assert.Equal(t, float64(2), resp["total"])
}

func TestListPrimitivesPerPageABC(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives?per_page=abc", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Contains(t, resp["error"], "per_page")
}

func TestListPrimitivesPageABC(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives?page=abc", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestListPrimitivesNoPrimitives(t *testing.T) {
	reg := primitives.NewRegistry()
	config := Config{AppName: "Empty", AppVersion: "1.0.0"}
	srv := New(config, reg)
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, float64(0), resp["total"])
	// Primitives should be nil/null or empty
	assert.NotNil(t, resp)
}

func TestListPrimitivesPaginationMetadata(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives?page=1&per_page=1", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	assert.Equal(t, float64(1), resp["page"])
	assert.Equal(t, float64(1), resp["per_page"])
	assert.Equal(t, float64(2), resp["total"])

	prims := resp["primitives"].([]interface{})
	assert.Len(t, prims, 1)
}
