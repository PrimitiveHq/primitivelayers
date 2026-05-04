package embed

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/render"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
)

func setupTestServer() *Server {
	reg := primitives.NewRegistry()
	engine := compose.NewEngine(reg)
	renderer := render.NewEngine(reg, engine)

	srv := NewServer(Config{
		AllowedOrigins: []string{"http://localhost:3000"},
		DefaultTheme:   "light",
	}, reg, renderer)

	srv.RegisterComposition("test-comp", &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
			},
		},
	})

	return srv
}

func TestEmbedEndpoint(t *testing.T) {
	srv := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/embed/test-comp", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
	assert.Contains(t, w.Body.String(), "layout-grid")
	assert.Contains(t, w.Body.String(), "pl-embed-container")
}

func TestEmbedThemeParam(t *testing.T) {
	srv := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/embed/test-comp?theme=dark", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `data-theme="dark"`)
}

func TestEmbedNotFound(t *testing.T) {
	srv := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/embed/nonexistent", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestWebComponentEndpoint(t *testing.T) {
	srv := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/embed/test-comp/component.js", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "javascript")
	assert.Contains(t, w.Body.String(), "PLComposition")
	assert.Contains(t, w.Body.String(), "pl-composition")
}

func TestCSPHeaders(t *testing.T) {
	srv := setupTestServer()
	handler := srv.Handler()

	req := httptest.NewRequest("GET", "/embed/test-comp", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	csp := w.Header().Get("Content-Security-Policy")
	assert.Contains(t, csp, "frame-ancestors")
	assert.Contains(t, csp, "http://localhost:3000")
}

func TestOriginAllowed(t *testing.T) {
	srv := setupTestServer()
	assert.True(t, srv.isOriginAllowed("http://localhost:3000"))
	assert.False(t, srv.isOriginAllowed("http://evil.com"))
	assert.False(t, srv.isOriginAllowed(""))
}
