package playground

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
)

func setupTestHandler() http.Handler {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display", Description: "Shows metrics"},
	})
	reg.Register(&primitives.Primitive{
		ID:      "layout-grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "arrange", Description: "Grid layout"},
	})

	engine := compose.NewEngine(reg)
	return Handler(reg, engine, Config{BasePath: "/playground"})
}

func TestServePlayground(t *testing.T) {
	h := setupTestHandler()
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
	assert.Contains(t, w.Body.String(), "PrimitiveLayers Playground")
	assert.Contains(t, w.Body.String(), "metric-card")
}

func TestListPrimitivesAPI(t *testing.T) {
	h := setupTestHandler()
	req := httptest.NewRequest("GET", "/api/primitives", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "metric-card")
	assert.Contains(t, w.Body.String(), "layout-grid")
}

func TestValidateAPI(t *testing.T) {
	h := setupTestHandler()
	body := `{"composition":{"root":{"primitive":"layout-grid","children":[{"slot":"default","primitive":"metric-card"}]}}}`
	req := httptest.NewRequest("POST", "/api/validate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestExportAPI(t *testing.T) {
	h := setupTestHandler()
	body := `{"root":{"primitive":"layout-grid","children":[]}}`
	req := httptest.NewRequest("POST", "/api/export", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Disposition"), "composition.json")
}
