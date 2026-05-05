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

// --- Additional tests for validateComposition ---

func TestValidateAPI_MalformedJSON(t *testing.T) {
	h := setupTestHandler()
	req := httptest.NewRequest("POST", "/api/validate", strings.NewReader(`{not valid json}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid request body")
}

func TestValidateAPI_EmptyBody(t *testing.T) {
	h := setupTestHandler()
	req := httptest.NewRequest("POST", "/api/validate", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestValidateAPI_ContentType(t *testing.T) {
	h := setupTestHandler()
	body := `{"composition":{"root":{"primitive":"layout-grid"}}}`
	req := httptest.NewRequest("POST", "/api/validate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

// --- Additional tests for exportComposition ---

func TestExportAPI_MalformedBody(t *testing.T) {
	h := setupTestHandler()
	req := httptest.NewRequest("POST", "/api/export", strings.NewReader(`{invalid}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid composition")
}

func TestExportAPI_ContentDisposition(t *testing.T) {
	h := setupTestHandler()
	body := `{"root":{"primitive":"metric-card","config":{"title":"Revenue"}}}`
	req := httptest.NewRequest("POST", "/api/export", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "attachment; filename=composition.json", w.Header().Get("Content-Disposition"))
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

func TestExportAPI_LargeComposition(t *testing.T) {
	h := setupTestHandler()
	// Build a composition with many children
	children := ""
	for i := 0; i < 100; i++ {
		if i > 0 {
			children += ","
		}
		children += `{"slot":"default","primitive":"metric-card","config":{"title":"Card"}}`
	}
	body := `{"root":{"primitive":"layout-grid","children":[` + children + `]}}`
	req := httptest.NewRequest("POST", "/api/export", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "composition")
}

func TestExportAPI_EmptyBody(t *testing.T) {
	h := setupTestHandler()
	req := httptest.NewRequest("POST", "/api/export", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
