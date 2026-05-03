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
