package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// StdioTransport handles MCP communication over stdin/stdout (JSON-RPC over newline-delimited JSON).
type StdioTransport struct {
	bridge *Bridge
}

// NewStdioTransport creates a transport that reads from reader and writes to writer.
func NewStdioTransport(bridge *Bridge) *StdioTransport {
	return &StdioTransport{bridge: bridge}
}

// Serve reads JSON-RPC messages from reader, processes them, and writes responses to writer.
func (t *StdioTransport) Serve(ctx context.Context, reader io.Reader, writer io.Writer) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 1<<20), 1<<20) // 1MB buffer

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		resp := t.bridge.HandleMessage(ctx, json.RawMessage(line))
		if resp == nil {
			continue // notification, no response needed
		}

		out, err := json.Marshal(resp)
		if err != nil {
			log.Printf("mcp stdio: marshal error: %v", err)
			continue
		}
		fmt.Fprintf(writer, "%s\n", out)
	}

	return scanner.Err()
}

// SSETransport handles MCP communication over Server-Sent Events (SSE).
type SSETransport struct {
	bridge *Bridge
	mu     sync.Mutex
}

// NewSSETransport creates an SSE transport backed by the given bridge.
func NewSSETransport(bridge *Bridge) *SSETransport {
	return &SSETransport{bridge: bridge}
}

// HandleSSE serves the SSE endpoint for MCP clients.
func (t *SSETransport) HandleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	// Send the endpoint event telling the client where to POST messages
	fmt.Fprintf(w, "event: endpoint\ndata: /mcp/message\n\n")
	flusher.Flush()

	// Keep connection alive with periodic pings
	ctx := r.Context()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

// HandleMessage processes a JSON-RPC message posted by the MCP client and returns the response.
func (t *SSETransport) HandleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ct := r.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		http.Error(w, "content-type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	t.mu.Lock()
	resp := t.bridge.HandleMessage(r.Context(), body)
	t.mu.Unlock()

	if resp == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
