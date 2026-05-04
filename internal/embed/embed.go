// Package embed provides a composition embedding API with iframe endpoints,
// web component definitions, CSP headers, and cross-origin messaging.
package embed

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/render"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// Config holds embed server configuration.
type Config struct {
	AllowedOrigins []string `json:"allowed_origins"`
	DefaultTheme   string   `json:"default_theme"`
}

// Server handles composition embedding endpoints.
type Server struct {
	config   Config
	registry *primitives.Registry
	renderer *render.Engine
	// compositions stores embedded compositions by ID (in production, backed by storage)
	compositions map[string]*compose.CompositionTree
}

// NewServer creates a new embed server.
func NewServer(config Config, registry *primitives.Registry, renderer *render.Engine) *Server {
	if config.DefaultTheme == "" {
		config.DefaultTheme = "light"
	}
	return &Server{
		config:       config,
		registry:     registry,
		renderer:     renderer,
		compositions: make(map[string]*compose.CompositionTree),
	}
}

// RegisterComposition adds a composition for embedding.
func (s *Server) RegisterComposition(id string, tree *compose.CompositionTree) {
	s.compositions[id] = tree
}

// Handler returns the Chi router with embed endpoints.
func (s *Server) Handler() chi.Router {
	r := chi.NewRouter()

	r.Use(s.cspMiddleware)
	r.Get("/embed/{compositionID}", s.handleEmbed)
	r.Get("/embed/{compositionID}/component.js", s.handleWebComponent)

	return r
}

func (s *Server) cspMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := s.isOriginAllowed(origin)

		if allowed && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}

		// CSP: allow framing from allowed origins
		frameAncestors := "'self'"
		if len(s.config.AllowedOrigins) > 0 {
			frameAncestors = strings.Join(s.config.AllowedOrigins, " ")
		}
		w.Header().Set("Content-Security-Policy",
			fmt.Sprintf("frame-ancestors %s; default-src 'self' 'unsafe-inline'", frameAncestors))
		w.Header().Set("X-Frame-Options", fmt.Sprintf("ALLOW-FROM %s", frameAncestors))

		next.ServeHTTP(w, r)
	})
}

func (s *Server) isOriginAllowed(origin string) bool {
	if origin == "" {
		return false
	}
	for _, allowed := range s.config.AllowedOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}
	return false
}

func (s *Server) handleEmbed(w http.ResponseWriter, r *http.Request) {
	compositionID := chi.URLParam(r, "compositionID")
	theme := r.URL.Query().Get("theme")
	if theme == "" {
		theme = s.config.DefaultTheme
	}

	tree, ok := s.compositions[compositionID]
	if !ok {
		http.Error(w, "composition not found", http.StatusNotFound)
		return
	}

	treeJSON, _ := json.Marshal(tree)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")

	fmt.Fprintf(w, embedHTML, html.EscapeString(compositionID), theme, string(treeJSON))
}

func (s *Server) handleWebComponent(w http.ResponseWriter, r *http.Request) {
	compositionID := chi.URLParam(r, "compositionID")

	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")

	fmt.Fprintf(w, webComponentJS, compositionID)
}

const embedHTML = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>PL Composition: %s</title>
<style>
  :root {
    --pl-bg: #ffffff;
    --pl-text: #1a1a1a;
    --pl-border: #e5e7eb;
    --pl-accent: #3b82f6;
    --pl-font: system-ui, -apple-system, sans-serif;
  }
  [data-theme="dark"] {
    --pl-bg: #1a1a2e;
    --pl-text: #e5e7eb;
    --pl-border: #374151;
    --pl-accent: #60a5fa;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    font-family: var(--pl-font);
    background: var(--pl-bg);
    color: var(--pl-text);
    padding: 16px;
  }
  .pl-embed-container {
    border: 1px solid var(--pl-border);
    border-radius: 8px;
    padding: 16px;
    min-height: 100px;
  }
  .pl-node { padding: 8px; margin: 4px 0; border-left: 3px solid var(--pl-accent); }
  .pl-node-label { font-weight: 600; font-size: 14px; }
  .pl-children { margin-left: 20px; }
</style>
</head>
<body data-theme="%s">
<div class="pl-embed-container" id="pl-root"></div>
<script>
const composition = %s;
function renderNode(node) {
  const el = document.createElement('div');
  el.className = 'pl-node';
  el.innerHTML = '<div class="pl-node-label">' + (node.primitive || 'unknown') + '</div>';
  if (node.children) {
    const children = document.createElement('div');
    children.className = 'pl-children';
    node.children.forEach(c => children.appendChild(renderNode(c)));
    el.appendChild(children);
  }
  return el;
}
document.getElementById('pl-root').appendChild(renderNode(composition.root || composition));

// PostMessage bridge for cross-origin communication
window.addEventListener('message', function(e) {
  if (e.data && e.data.type === 'pl-theme-change') {
    document.body.setAttribute('data-theme', e.data.theme);
  }
  if (e.data && e.data.type === 'pl-request-composition') {
    window.parent.postMessage({type: 'pl-composition-data', data: composition}, '*');
  }
});

// Forward click events
document.addEventListener('click', function(e) {
  const node = e.target.closest('.pl-node');
  if (node) {
    const label = node.querySelector('.pl-node-label');
    window.parent.postMessage({
      type: 'pl-node-click',
      primitive: label ? label.textContent : ''
    }, '*');
    document.dispatchEvent(new CustomEvent('pl-interaction', {
      detail: { primitive: label ? label.textContent : '' }
    }));
  }
});
</script>
</body>
</html>`

const webComponentJS = `
class PLComposition extends HTMLElement {
  static get observedAttributes() {
    return ['src', 'theme', 'interactive'];
  }

  constructor() {
    super();
    this.attachShadow({ mode: 'open' });
  }

  connectedCallback() {
    this.render();
  }

  attributeChangedCallback(name, oldVal, newVal) {
    if (oldVal !== newVal) this.render();
  }

  render() {
    const src = this.getAttribute('src') || '/embed/%s';
    const theme = this.getAttribute('theme') || 'light';
    const interactive = this.hasAttribute('interactive');

    const url = new URL(src, window.location.origin);
    url.searchParams.set('theme', theme);
    if (interactive) url.searchParams.set('interactive', 'true');

    this.shadowRoot.innerHTML = ` + "`" + `
      <style>
        :host { display: block; width: 100%%; min-height: 200px; }
        iframe { width: 100%%; height: 100%%; border: none; border-radius: 8px; }
      </style>
      <iframe src="${url.toString()}" loading="lazy"></iframe>
    ` + "`" + `;

    const iframe = this.shadowRoot.querySelector('iframe');
    window.addEventListener('message', (e) => {
      if (e.data && e.data.type && e.data.type.startsWith('pl-')) {
        this.dispatchEvent(new CustomEvent(e.data.type, { detail: e.data }));
      }
    });
  }
}

if (!customElements.get('pl-composition')) {
  customElements.define('pl-composition', PLComposition);
}
`
