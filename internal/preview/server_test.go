package preview

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
)

func TestNewServer(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)
	assert.NotNil(t, srv)
	assert.Equal(t, 4300, srv.port)
	assert.Equal(t, ".", srv.watchDir)
	assert.Equal(t, 200, srv.debounceMs)
}

func TestDefaultDeviceFrames(t *testing.T) {
	assert.Len(t, DefaultDeviceFrames, 3)
	assert.Equal(t, "mobile", DefaultDeviceFrames[0].Name)
	assert.Equal(t, 375, DefaultDeviceFrames[0].Width)
}

func TestPreviewHTML(t *testing.T) {
	html := previewHTML(4300)
	assert.Contains(t, html, "PrimitiveLayers")
	assert.Contains(t, html, "4300")
	assert.Contains(t, html, "EventSource")
}

func TestBroadcast_NoClients(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)
	// Should not panic with no clients
	srv.broadcast(PreviewUpdate{Type: "test"})
}

func TestAddRemoveClient(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)

	client := &Client{
		ID:     "test-client",
		Events: make(chan []byte, 10),
		Done:   make(chan struct{}),
	}

	srv.addClient(client)
	assert.Len(t, srv.clients, 1)

	srv.removeClient("test-client")
	assert.Empty(t, srv.clients)
}

// --- checkForChanges tests ---

func TestCheckForChanges_NoFiles(t *testing.T) {
	dir := t.TempDir()
	reg := primitives.NewRegistry()
	srv := NewServer(dir, 4300, reg)
	// Should not panic with empty directory
	srv.checkForChanges()
	assert.Empty(t, srv.lastHashes)
}

func TestCheckForChanges_DetectsNewFile(t *testing.T) {
	dir := t.TempDir()
	reg := primitives.NewRegistry()
	srv := NewServer(dir, 4300, reg)

	// Write a JSON file
	filePath := filepath.Join(dir, "test.json")
	os.WriteFile(filePath, []byte(`{"primitive":"btn"}`), 0644)

	// First scan: records hash but does not broadcast
	srv.checkForChanges()
	assert.Contains(t, srv.lastHashes, filePath)
}

func TestCheckForChanges_DetectsChange(t *testing.T) {
	dir := t.TempDir()
	reg := primitives.NewRegistry()
	srv := NewServer(dir, 4300, reg)

	filePath := filepath.Join(dir, "test.json")
	os.WriteFile(filePath, []byte(`{"id":"btn"}`), 0644)

	// First scan
	srv.checkForChanges()
	oldHash := srv.lastHashes[filePath]

	// Modify file
	os.WriteFile(filePath, []byte(`{"id":"btn","version":"2.0"}`), 0644)

	// Add a client to capture broadcast
	client := &Client{ID: "c1", Events: make(chan []byte, 10), Done: make(chan struct{})}
	srv.addClient(client)
	defer srv.removeClient("c1")

	srv.checkForChanges()
	newHash := srv.lastHashes[filePath]
	assert.NotEqual(t, oldHash, newHash)
}

func TestCheckForChanges_SameContentSkipped(t *testing.T) {
	dir := t.TempDir()
	reg := primitives.NewRegistry()
	srv := NewServer(dir, 4300, reg)

	filePath := filepath.Join(dir, "test.json")
	os.WriteFile(filePath, []byte(`{"id":"btn"}`), 0644)

	srv.checkForChanges()
	hash1 := srv.lastHashes[filePath]

	// No change
	srv.checkForChanges()
	hash2 := srv.lastHashes[filePath]
	assert.Equal(t, hash1, hash2)
}

// --- handleFileChange tests ---

func TestHandleFileChange_Composition(t *testing.T) {
	dir := t.TempDir()
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "layout", Version: "1.0.0", Kind: "layout",
		Intent: primitives.Intent{Primary: "layout"},
	})
	srv := NewServer(dir, 4300, reg)

	client := &Client{ID: "c1", Events: make(chan []byte, 10), Done: make(chan struct{})}
	srv.addClient(client)
	defer srv.removeClient("c1")

	data := []byte(`{"composition":{"root":{"primitive":"layout"}}}`)
	srv.handleFileChange("/test.json", data)

	select {
	case msg := <-client.Events:
		var update PreviewUpdate
		json.Unmarshal(msg, &update)
		assert.Equal(t, "validation", update.Type)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for broadcast")
	}
}

func TestHandleFileChange_Primitive(t *testing.T) {
	dir := t.TempDir()
	reg := primitives.NewRegistry()
	srv := NewServer(dir, 4300, reg)

	client := &Client{ID: "c1", Events: make(chan []byte, 10), Done: make(chan struct{})}
	srv.addClient(client)
	defer srv.removeClient("c1")

	data := []byte(`{"id":"btn","version":"1.0.0","kind":"ui","intent":{"primary":"interaction"}}`)
	srv.handleFileChange("/btn.json", data)

	select {
	case msg := <-client.Events:
		var update PreviewUpdate
		json.Unmarshal(msg, &update)
		assert.Equal(t, "composition", update.Type)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for broadcast")
	}
}

func TestHandleFileChange_UnrecognizedFormat(t *testing.T) {
	dir := t.TempDir()
	reg := primitives.NewRegistry()
	srv := NewServer(dir, 4300, reg)

	client := &Client{ID: "c1", Events: make(chan []byte, 10), Done: make(chan struct{})}
	srv.addClient(client)
	defer srv.removeClient("c1")

	srv.handleFileChange("/random.json", []byte(`{"random":"data"}`))

	select {
	case msg := <-client.Events:
		var update PreviewUpdate
		json.Unmarshal(msg, &update)
		assert.Equal(t, "error", update.Type)
		assert.Contains(t, update.Error, "unrecognized")
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for broadcast")
	}
}

// --- handleValidate tests ---

func TestHandleValidate_POST(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "layout", Version: "1.0.0", Kind: "layout",
		Intent: primitives.Intent{Primary: "layout"},
	})
	srv := NewServer(".", 4300, reg)

	body, _ := json.Marshal(compose.ValidateRequest{
		Composition: compose.CompositionTree{
			Root: compose.PrimitiveInstance{Primitive: "layout"},
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/api/validate", bytes.NewReader(body))
	w := httptest.NewRecorder()
	srv.handleValidate(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

func TestHandleValidate_MethodNotAllowed(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)

	req := httptest.NewRequest(http.MethodGet, "/api/validate", nil)
	w := httptest.NewRecorder()
	srv.handleValidate(w, req)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestHandleValidate_InvalidBody(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)

	req := httptest.NewRequest(http.MethodPost, "/api/validate", bytes.NewReader([]byte("bad")))
	w := httptest.NewRecorder()
	srv.handleValidate(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- handleGetComposition tests ---

func TestHandleGetComposition(t *testing.T) {
	dir := t.TempDir()
	reg := primitives.NewRegistry()
	srv := NewServer(dir, 4300, reg)

	// Write a composition file
	compJSON := `{"composition":{"root":{"primitive":"layout"}}}`
	os.WriteFile(filepath.Join(dir, "test-comp.json"), []byte(compJSON), 0644)

	req := httptest.NewRequest(http.MethodGet, "/api/composition", nil)
	w := httptest.NewRecorder()
	srv.handleGetComposition(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	comps, ok := resp["compositions"].([]interface{})
	assert.True(t, ok)
	assert.GreaterOrEqual(t, len(comps), 1)
}

// --- handleGetFrames tests ---

func TestHandleGetFrames(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)

	req := httptest.NewRequest(http.MethodGet, "/api/frames", nil)
	w := httptest.NewRecorder()
	srv.handleGetFrames(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	assert.NotNil(t, resp["frames"])
}

// --- handleSSE tests ---

func TestHandleSSE(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	srv.handleSSE(w, req)

	assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))
	assert.Contains(t, w.Body.String(), "connected")
}

// --- handlePreviewUI tests ---

func TestHandlePreviewUI(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	srv.handlePreviewUI(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
	assert.Contains(t, w.Body.String(), "PrimitiveLayers")
}

func TestHandlePreviewUI_NotRoot(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(".", 4300, reg)

	req := httptest.NewRequest(http.MethodGet, "/other", nil)
	w := httptest.NewRecorder()
	srv.handlePreviewUI(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- Server lifecycle tests ---

func TestServerStop(t *testing.T) {
	reg := primitives.NewRegistry()
	srv := NewServer(t.TempDir(), 4300, reg)
	// Stop should not panic
	srv.Stop()
}
