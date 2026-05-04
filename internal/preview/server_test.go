package preview

import (
	"testing"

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
