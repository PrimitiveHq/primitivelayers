package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTransportBridge() *Bridge {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "btn", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "interaction", Description: "Button"},
	})
	engine := compose.NewEngine(reg)
	return NewBridge(reg, engine, "test-server", "0.1.0")
}

// --- StdioTransport tests ---

func TestStdioTransport_Serve_PingMessage(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewStdioTransport(bridge)

	msg := `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n"
	reader := strings.NewReader(msg)
	var writer bytes.Buffer

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := transport.Serve(ctx, reader, &writer)
	require.NoError(t, err)

	output := writer.String()
	assert.Contains(t, output, `"jsonrpc":"2.0"`)
	assert.Contains(t, output, `"id":1`)
}

func TestStdioTransport_Serve_InitializeMessage(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewStdioTransport(bridge)

	msg := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}` + "\n"
	reader := strings.NewReader(msg)
	var writer bytes.Buffer

	err := transport.Serve(context.Background(), reader, &writer)
	require.NoError(t, err)

	output := writer.String()
	assert.Contains(t, output, "test-server")
}

func TestStdioTransport_Serve_MultipleMessages(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewStdioTransport(bridge)

	msgs := `{"jsonrpc":"2.0","id":1,"method":"ping"}
{"jsonrpc":"2.0","id":2,"method":"ping"}
`
	reader := strings.NewReader(msgs)
	var writer bytes.Buffer

	err := transport.Serve(context.Background(), reader, &writer)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(writer.String()), "\n")
	assert.Equal(t, 2, len(lines))
}

func TestStdioTransport_Serve_EmptyLines(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewStdioTransport(bridge)

	msgs := "\n\n" + `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n\n"
	reader := strings.NewReader(msgs)
	var writer bytes.Buffer

	err := transport.Serve(context.Background(), reader, &writer)
	require.NoError(t, err)

	// Should have exactly 1 response (empty lines skipped)
	lines := strings.Split(strings.TrimSpace(writer.String()), "\n")
	assert.Equal(t, 1, len(lines))
}

func TestStdioTransport_Serve_Notification(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewStdioTransport(bridge)

	// Notifications return nil from HandleMessage
	msg := `{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"
	reader := strings.NewReader(msg)
	var writer bytes.Buffer

	err := transport.Serve(context.Background(), reader, &writer)
	require.NoError(t, err)

	// No output for notification
	assert.Empty(t, strings.TrimSpace(writer.String()))
}

func TestStdioTransport_Serve_ContextCancellation(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewStdioTransport(bridge)

	// Use a reader that blocks forever
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	// Use a pipe-like reader that never returns data
	reader := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n")
	var writer bytes.Buffer

	// Should process the available message before context check on next scan
	transport.Serve(ctx, reader, &writer)
}

func TestStdioTransport_Serve_ToolsList(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewStdioTransport(bridge)

	msg := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}` + "\n"
	reader := strings.NewReader(msg)
	var writer bytes.Buffer

	err := transport.Serve(context.Background(), reader, &writer)
	require.NoError(t, err)

	output := writer.String()
	assert.Contains(t, output, "tools")
}

// --- SSETransport tests ---

func TestSSETransport_HandleSSE_Headers(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewSSETransport(bridge)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/mcp/sse", nil)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	transport.HandleSSE(w, req)

	assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", w.Header().Get("Cache-Control"))
	assert.Equal(t, "keep-alive", w.Header().Get("Connection"))
	assert.Equal(t, "no", w.Header().Get("X-Accel-Buffering"))
}

func TestSSETransport_HandleSSE_EndpointEvent(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewSSETransport(bridge)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/mcp/sse", nil)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	transport.HandleSSE(w, req)

	body := w.Body.String()
	assert.Contains(t, body, "event: endpoint")
	assert.Contains(t, body, "data: /mcp/message")
}

// --- SSETransport.HandleMessage tests ---

func TestSSETransport_HandleMessage_ValidJSONRPC(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewSSETransport(bridge)

	body, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "ping",
	})

	req := httptest.NewRequest(http.MethodPost, "/mcp/message", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	transport.HandleMessage(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, "2.0", resp.JSONRPC)
}

func TestSSETransport_HandleMessage_InvalidContentType(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewSSETransport(bridge)

	req := httptest.NewRequest(http.MethodPost, "/mcp/message", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()

	transport.HandleMessage(w, req)

	assert.Equal(t, http.StatusUnsupportedMediaType, w.Code)
}

func TestSSETransport_HandleMessage_MethodNotAllowed(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewSSETransport(bridge)

	req := httptest.NewRequest(http.MethodGet, "/mcp/message", nil)
	w := httptest.NewRecorder()

	transport.HandleMessage(w, req)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestSSETransport_HandleMessage_MalformedBody(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewSSETransport(bridge)

	req := httptest.NewRequest(http.MethodPost, "/mcp/message", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	transport.HandleMessage(w, req)

	// Should return a parse error response (200 with error in JSON-RPC)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)
	assert.NotNil(t, resp.Error)
}

func TestSSETransport_HandleMessage_Notification(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewSSETransport(bridge)

	body, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	})

	req := httptest.NewRequest(http.MethodPost, "/mcp/message", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	transport.HandleMessage(w, req)

	// Notification returns 202 Accepted with no body
	assert.Equal(t, http.StatusAccepted, w.Code)
}

func TestSSETransport_HandleMessage_Initialize(t *testing.T) {
	bridge := setupTransportBridge()
	transport := NewSSETransport(bridge)

	body, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]interface{}{},
	})

	req := httptest.NewRequest(http.MethodPost, "/mcp/message", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	transport.HandleMessage(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "test-server")

	_ = require.NoError // prevent unused import
}
