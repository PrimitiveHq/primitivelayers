package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompositionValidation_ValidComposition(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	body := compose.ValidateRequest{
		Composition: compose.CompositionTree{
			Root: compose.PrimitiveInstance{
				Primitive: "layout-grid",
				Version:   "1.0.0",
				Children: []compose.ChildAssignment{
					{
						Slot:      "default",
						Primitive: "metric-card",
						Version:   "1.2.0",
						Config:    map[string]interface{}{"metric": "revenue"},
					},
				},
			},
		},
	}

	jsonBody, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/compose/validate", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp compose.ValidateResponse
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp.Valid)
	assert.Empty(t, resp.Errors)
}

func TestCompositionValidation_UnknownPrimitive(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	body := compose.ValidateRequest{
		Composition: compose.CompositionTree{
			Root: compose.PrimitiveInstance{
				Primitive: "nonexistent-widget",
				Version:   "1.0.0",
			},
		},
	}

	jsonBody, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/compose/validate", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp compose.ValidateResponse
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.False(t, resp.Valid)
	assert.NotEmpty(t, resp.Errors)
}

func TestCompositionValidation_ConflictingPrimitives(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "prim-a", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "do-a"},
		Constraints: &primitives.CompositionConstraints{
			ConflictsWith: []string{"prim-b"},
			AllowedIn:     []string{"*"},
		},
	})
	reg.Register(&primitives.Primitive{
		ID: "prim-b", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "do-b"},
		Constraints: &primitives.CompositionConstraints{
			ConflictsWith: []string{"prim-a"},
			AllowedIn:     []string{"*"},
		},
	})
	reg.Register(&primitives.Primitive{
		ID: "container", Version: "1.0.0", Kind: primitives.KindLayout,
		Intent: primitives.Intent{Primary: "contain"},
		Constraints: &primitives.CompositionConstraints{
			CanContain: []string{"*"},
		},
	})

	srv := New(Config{AppName: "ConflictTest", AppVersion: "1.0.0"}, reg)
	handler := srv.Handler()

	body := compose.ValidateRequest{
		Composition: compose.CompositionTree{
			Root: compose.PrimitiveInstance{
				Primitive: "container",
				Children: []compose.ChildAssignment{
					{Slot: "default", Primitive: "prim-a"},
					{Slot: "default", Primitive: "prim-b"},
				},
			},
		},
	}

	jsonBody, err := json.Marshal(body)
	require.NoError(t, err)

	req := httptest.NewRequest("POST", "/compose/validate", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp compose.ValidateResponse
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.False(t, resp.Valid)

	// With deduplication, should have exactly 1 conflict error, not 2
	conflictCount := 0
	for _, e := range resp.Errors {
		if e.Code == "CONFLICT" {
			conflictCount++
		}
	}
	assert.Equal(t, 1, conflictCount, "symmetric conflicts should be deduplicated")
}

func TestCompositionValidation_BadContentType(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("POST", "/compose/validate", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnsupportedMediaType, w.Code)
}

func TestCompositionValidation_InvalidJSON(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("POST", "/compose/validate", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetPrimitiveSchema(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives/metric-card/schema", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	// Schema should contain config properties
	assert.NotNil(t, resp["config"])
}

func TestGetPrimitiveSchema_NotFound(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives/nonexistent/schema", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetPrimitiveVersions(t *testing.T) {
	srv, reg := setupTestServer()
	// Register a second version to have a list
	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-single-metric"},
		Metadata: &primitives.PrimitiveMetadata{
			Deprecated: true,
		},
	})

	handler := srv.Handler()
	req := httptest.NewRequest("GET", "/primitives/metric-card/versions", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "metric-card", resp["id"])
	versions := resp["versions"].([]interface{})
	assert.GreaterOrEqual(t, len(versions), 1)

	// Check that deprecated flag appears
	hasDeprecated := false
	for _, v := range versions {
		vm := v.(map[string]interface{})
		if dep, ok := vm["deprecated"]; ok && dep == true {
			hasDeprecated = true
		}
	}
	assert.True(t, hasDeprecated)
}

func TestGetPrimitiveVersions_NotFound(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/primitives/nonexistent/versions", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetPrimitiveConstraints(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/constraints/metric-card", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "metric-card", resp["id"])
	assert.NotNil(t, resp["constraints"])
}

func TestGetPrimitiveConstraints_NullConstraints(t *testing.T) {
	srv, reg := setupTestServer()
	reg.Register(&primitives.Primitive{
		ID:      "no-constraints",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "test"},
	})

	handler := srv.Handler()
	req := httptest.NewRequest("GET", "/constraints/no-constraints", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, "no-constraints", resp["id"])
	assert.Nil(t, resp["constraints"])
}

func TestGetPrimitiveConstraints_NotFound(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/constraints/nonexistent", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestRenderComposition_Valid(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	body := map[string]interface{}{
		"composition": map[string]interface{}{
			"root": map[string]interface{}{
				"primitive": "layout-grid",
				"children": []map[string]interface{}{
					{"slot": "default", "primitive": "metric-card", "config": map[string]interface{}{"metric": "rev"}},
				},
			},
		},
		"target": "json-tree",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/compose/render", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "json-tree", resp["target"])
}

func TestRenderComposition_MissingContentType(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("POST", "/compose/render", bytes.NewReader([]byte("{}")))
	// No Content-Type header
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnsupportedMediaType, w.Code)
}

func TestRenderComposition_InvalidBody(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("POST", "/compose/render", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRenderComposition_UnknownTarget(t *testing.T) {
	srv, _ := setupTestServer()
	handler := srv.Handler()

	body := map[string]interface{}{
		"composition": map[string]interface{}{
			"root": map[string]interface{}{
				"primitive": "layout-grid",
			},
		},
		"target": "nonexistent-target",
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest("POST", "/compose/render", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
