// Package preview implements a hot-reloading composition preview server that
// watches primitive/composition files, re-validates on change, and streams
// updates to connected clients via WebSocket.
package preview

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// DeviceFrame represents a responsive viewport preset.
type DeviceFrame struct {
	Name   string `json:"name"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Label  string `json:"label"`
}

// DefaultDeviceFrames provides standard responsive device presets.
var DefaultDeviceFrames = []DeviceFrame{
	{Name: "mobile", Width: 375, Height: 812, Label: "Mobile"},
	{Name: "tablet", Width: 768, Height: 1024, Label: "Tablet"},
	{Name: "desktop", Width: 1440, Height: 900, Label: "Desktop"},
}

// PreviewUpdate is sent to connected clients when files change.
type PreviewUpdate struct {
	Type        string      `json:"type"` // "validation", "composition", "error"
	Timestamp   time.Time   `json:"timestamp"`
	FilePath    string      `json:"file_path,omitempty"`
	Composition interface{} `json:"composition,omitempty"`
	Validation  interface{} `json:"validation,omitempty"`
	Error       string      `json:"error,omitempty"`
}

// Client represents a connected SSE client.
type Client struct {
	ID     string
	Events chan []byte
	Done   chan struct{}
}

// Server is the live composition preview server.
type Server struct {
	mu          sync.RWMutex
	watchDir    string
	port        int
	registry    *primitives.Registry
	engine      *compose.Engine
	clients     map[string]*Client
	lastHashes  map[string]string
	stopCh      chan struct{}
	debounceMs  int
}

// NewServer creates a new preview server.
func NewServer(watchDir string, port int, registry *primitives.Registry) *Server {
	engine := compose.NewEngine(registry)
	return &Server{
		watchDir:   watchDir,
		port:       port,
		registry:   registry,
		engine:     engine,
		clients:    make(map[string]*Client),
		lastHashes: make(map[string]string),
		stopCh:     make(chan struct{}),
		debounceMs: 200,
	}
}

// Start begins watching files and serving the preview UI.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handlePreviewUI)
	mux.HandleFunc("/events", s.handleSSE)
	mux.HandleFunc("/api/composition", s.handleGetComposition)
	mux.HandleFunc("/api/frames", s.handleGetFrames)
	mux.HandleFunc("/api/validate", s.handleValidate)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.port),
		Handler: mux,
	}

	// Start file watcher in background
	go s.watchFiles(ctx)

	go func() {
		<-ctx.Done()
		srv.Shutdown(context.Background())
	}()

	log.Printf("Preview server starting on http://localhost:%d", s.port)
	log.Printf("Watching: %s", s.watchDir)

	return srv.ListenAndServe()
}

// Stop signals the server to shut down.
func (s *Server) Stop() {
	close(s.stopCh)
}

func (s *Server) watchFiles(ctx context.Context) {
	ticker := time.NewTicker(time.Duration(s.debounceMs) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkForChanges()
		}
	}
}

func (s *Server) checkForChanges() {
	files, err := filepath.Glob(filepath.Join(s.watchDir, "**/*.json"))
	if err != nil {
		return
	}
	// Also check root level
	rootFiles, _ := filepath.Glob(filepath.Join(s.watchDir, "*.json"))
	files = append(files, rootFiles...)

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		hash := fmt.Sprintf("%x", sha256.Sum256(data))

		s.mu.RLock()
		lastHash, exists := s.lastHashes[file]
		s.mu.RUnlock()

		if exists && lastHash == hash {
			continue
		}

		s.mu.Lock()
		s.lastHashes[file] = hash
		s.mu.Unlock()

		if !exists {
			continue // first scan, don't notify
		}

		s.handleFileChange(file, data)
	}
}

func (s *Server) handleFileChange(filePath string, data []byte) {
	update := PreviewUpdate{
		Timestamp: time.Now().UTC(),
		FilePath:  filePath,
	}

	// Try to parse as composition
	var wrapper struct {
		Composition compose.CompositionTree `json:"composition"`
	}
	if err := json.Unmarshal(data, &wrapper); err == nil && wrapper.Composition.Root.Primitive != "" {
		result := s.engine.Validate(context.Background(), compose.ValidateRequest{
			Composition: wrapper.Composition,
		})

		update.Type = "validation"
		update.Composition = wrapper.Composition
		update.Validation = result
	} else {
		// Try as primitive
		var prim primitives.Primitive
		if err := json.Unmarshal(data, &prim); err == nil && prim.ID != "" {
			s.registry.Register(&prim)
			update.Type = "composition"
			update.Composition = map[string]interface{}{
				"primitive_updated": prim.ID,
				"version":          prim.Version,
			}
		} else {
			update.Type = "error"
			update.Error = "unrecognized file format"
		}
	}

	s.broadcast(update)
}

func (s *Server) broadcast(update PreviewUpdate) {
	data, err := json.Marshal(update)
	if err != nil {
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, client := range s.clients {
		select {
		case client.Events <- data:
		default:
			// Client buffer full, skip
		}
	}
}

func (s *Server) addClient(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients[client.ID] = client
}

func (s *Server) removeClient(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if client, ok := s.clients[id]; ok {
		close(client.Events)
		delete(s.clients, id)
	}
}

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	client := &Client{
		ID:     fmt.Sprintf("client_%d", time.Now().UnixNano()),
		Events: make(chan []byte, 64),
		Done:   make(chan struct{}),
	}
	s.addClient(client)
	defer s.removeClient(client.ID)

	// Send initial connection event
	fmt.Fprintf(w, "data: {\"type\":\"connected\",\"client_id\":%q}\n\n", client.ID)
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case data, ok := <-client.Events:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func (s *Server) handleGetComposition(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	compFiles, _ := filepath.Glob(filepath.Join(s.watchDir, "*.json"))
	var compositions []interface{}

	for _, file := range compFiles {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var wrapper struct {
			Composition compose.CompositionTree `json:"composition"`
		}
		if err := json.Unmarshal(data, &wrapper); err == nil && wrapper.Composition.Root.Primitive != "" {
			compositions = append(compositions, map[string]interface{}{
				"file":        filepath.Base(file),
				"composition": wrapper.Composition,
			})
		}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"compositions": compositions,
	})
}

func (s *Server) handleGetFrames(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"frames": DefaultDeviceFrames,
	})
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req compose.ValidateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	result := s.engine.Validate(r.Context(), req)
	json.NewEncoder(w).Encode(result)
}

func (s *Server) handlePreviewUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, previewHTML(s.port))
}

func previewHTML(port int) string {
	return strings.ReplaceAll(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>PrimitiveLayers - Live Preview</title>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #1a1a2e; color: #e0e0e0; }
  .header { background: #16213e; padding: 12px 24px; display: flex; align-items: center; gap: 16px; border-bottom: 1px solid #0f3460; }
  .header h1 { font-size: 18px; color: #e94560; }
  .status { font-size: 12px; padding: 4px 8px; border-radius: 4px; }
  .status.connected { background: #0f5132; color: #75b798; }
  .status.disconnected { background: #842029; color: #ea868f; }
  .frames { display: flex; gap: 8px; margin-left: auto; }
  .frame-btn { padding: 6px 12px; border: 1px solid #0f3460; background: transparent; color: #e0e0e0; border-radius: 4px; cursor: pointer; font-size: 12px; }
  .frame-btn.active { background: #0f3460; border-color: #e94560; }
  .main { display: flex; height: calc(100vh - 49px); }
  .preview-area { flex: 1; display: flex; align-items: center; justify-content: center; padding: 24px; }
  .device-frame { background: #fff; border-radius: 8px; box-shadow: 0 4px 24px rgba(0,0,0,0.3); overflow: auto; transition: all 0.3s ease; }
  .sidebar { width: 320px; background: #16213e; border-left: 1px solid #0f3460; overflow-y: auto; }
  .sidebar h3 { padding: 12px 16px; font-size: 14px; border-bottom: 1px solid #0f3460; }
  .log-entry { padding: 8px 16px; border-bottom: 1px solid #0f3460; font-size: 12px; }
  .log-entry.error { border-left: 3px solid #e94560; }
  .log-entry.success { border-left: 3px solid #75b798; }
  .log-entry .time { color: #888; }
  .composition-tree { padding: 16px; font-family: monospace; font-size: 12px; white-space: pre-wrap; }
  .node { padding: 4px 8px; margin: 2px 0; border-radius: 4px; }
  .node:hover { background: rgba(233, 69, 96, 0.1); cursor: pointer; }
</style>
</head>
<body>
<div class="header">
  <h1>⚡ PrimitiveLayers Preview</h1>
  <span id="status" class="status disconnected">Disconnected</span>
  <div class="frames">
    <button class="frame-btn" onclick="setFrame(375,812,'mobile')">📱 Mobile</button>
    <button class="frame-btn active" onclick="setFrame(768,1024,'tablet')">📱 Tablet</button>
    <button class="frame-btn" onclick="setFrame(1440,900,'desktop')">🖥 Desktop</button>
  </div>
</div>
<div class="main">
  <div class="preview-area">
    <div id="device" class="device-frame" style="width:768px;height:600px;">
      <div id="preview" style="padding:16px;">
        <p style="color:#888;text-align:center;margin-top:40px;">Watching for composition changes...</p>
      </div>
    </div>
  </div>
  <div class="sidebar">
    <h3>📋 Activity Log</h3>
    <div id="log"></div>
    <h3>🌲 Composition Tree</h3>
    <div id="tree" class="composition-tree">No composition loaded</div>
  </div>
</div>
<script>
const port = PORT;
let es;
function connect() {
  es = new EventSource('/events');
  es.onopen = () => {
    document.getElementById('status').className = 'status connected';
    document.getElementById('status').textContent = 'Connected';
  };
  es.onerror = () => {
    document.getElementById('status').className = 'status disconnected';
    document.getElementById('status').textContent = 'Disconnected';
    setTimeout(connect, 2000);
  };
  es.onmessage = (e) => {
    const data = JSON.parse(e.data);
    addLog(data);
    if (data.composition) renderTree(data.composition);
    if (data.validation) renderValidation(data.validation);
  };
}
function addLog(data) {
  const log = document.getElementById('log');
  const entry = document.createElement('div');
  entry.className = 'log-entry ' + (data.type === 'error' ? 'error' : 'success');
  const time = new Date().toLocaleTimeString();
  entry.innerHTML = '<span class="time">' + time + '</span> ' + data.type + (data.file_path ? ': ' + data.file_path.split('/').pop() : '');
  log.prepend(entry);
  if (log.children.length > 50) log.removeChild(log.lastChild);
}
function renderTree(comp) {
  const tree = document.getElementById('tree');
  tree.textContent = JSON.stringify(comp, null, 2);
}
function renderValidation(val) {
  const preview = document.getElementById('preview');
  if (val.valid) {
    preview.innerHTML = '<div style="padding:16px"><p style="color:#75b798;">✅ Composition is valid</p><p style="color:#888;font-size:12px;">ID: '+val.composition_id+'</p></div>';
  } else {
    let html = '<div style="padding:16px"><p style="color:#e94560;">❌ Validation errors:</p>';
    (val.errors||[]).forEach(e => { html += '<p style="color:#ea868f;font-size:12px;margin:4px 0;">• '+e.message+'</p>'; });
    html += '</div>';
    preview.innerHTML = html;
  }
}
function setFrame(w, h, name) {
  document.getElementById('device').style.width = w+'px';
  document.getElementById('device').style.height = Math.min(h,600)+'px';
  document.querySelectorAll('.frame-btn').forEach(b => b.classList.remove('active'));
  event.target.classList.add('active');
}
connect();
</script>
</body>
</html>`, "PORT", fmt.Sprintf("%d", port))
}
