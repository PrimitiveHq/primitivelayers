// Package server implements the PrimitiveLayers discovery protocol HTTP server,
// providing REST endpoints for primitive registration, querying, constraint
// inspection, and composition validation.
package server

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/mcp"
	"github.com/primitivelayers/primitivelayers/internal/render"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

var filterParamPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Config holds server configuration
type Config struct {
	AppName        string   `json:"app_name"`
	AppVersion     string   `json:"app_version"`
	AppDescription string   `json:"app_description,omitempty"`
	Publisher      string   `json:"publisher,omitempty"`
	RenderTargets  []string `json:"render_targets,omitempty"`
	MaxDepth       int      `json:"max_composition_depth,omitempty"`
	MaxPrimitives  int      `json:"max_primitives_per_composition,omitempty"`
	CORSOrigins    []string `json:"cors_origins,omitempty"`
}

// Server is the PrimitiveLayers discovery server
type Server struct {
	config   Config
	registry *primitives.Registry
	engine   *compose.Engine
	renderer *render.Engine
	mcp      *mcp.SSETransport
}

// New creates a new PrimitiveLayers server
func New(config Config, registry *primitives.Registry) *Server {
	if config.MaxDepth == 0 {
		config.MaxDepth = 10
	}
	if config.MaxPrimitives == 0 {
		config.MaxPrimitives = 100
	}
	if len(config.RenderTargets) == 0 {
		config.RenderTargets = []string{"html", "json-tree"}
	}

	engine := compose.NewEngine(registry)
	engine.SetMaxDepth(config.MaxDepth)
	engine.SetMaxPrimitives(config.MaxPrimitives)

	bridge := mcp.NewBridge(registry, engine, config.AppName, config.AppVersion)
	sseTransport := mcp.NewSSETransport(bridge)
	renderer := render.NewEngine(registry, engine)

	return &Server{
		config:   config,
		registry: registry,
		engine:   engine,
		renderer: renderer,
		mcp:      sseTransport,
	}
}

// Handler returns the Chi router with all discovery endpoints
func (s *Server) Handler() chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.SetHeader("Content-Type", "application/json"))

	// CORS and security middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := ""
			if len(s.config.CORSOrigins) > 0 {
				reqOrigin := r.Header.Get("Origin")
				for _, allowed := range s.config.CORSOrigins {
					if allowed == "*" || allowed == reqOrigin {
						origin = allowed
						break
					}
				}
			} else {
				origin = "http://localhost:4200"
			}
			if origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				if origin != "*" {
					w.Header().Set("Vary", "Origin")
				}
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
			w.Header().Set("Referrer-Policy", "no-referrer")
			if r.Method == "OPTIONS" {
				w.Header().Set("Access-Control-Max-Age", "86400")
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	// Discovery endpoints
	r.Get("/discover", s.handleDiscover)
	r.Get("/primitives", s.handleListPrimitives)
	r.Get("/primitives/{id}", s.handleGetPrimitive)
	r.Get("/primitives/{id}/schema", s.handleGetPrimitiveSchema)
	r.Get("/primitives/{id}/versions", s.handleGetPrimitiveVersions)
	r.Get("/constraints", s.handleGetConstraints)
	r.Get("/constraints/{id}", s.handleGetPrimitiveConstraints)

	// Composition endpoints (rate-limited to prevent CPU exhaustion)
	r.With(middleware.Throttle(100)).Post("/compose/validate", s.handleValidateComposition)
	r.With(middleware.Throttle(100)).Post("/compose/render", s.handleRenderComposition)

	// Health check
	r.Get("/health", s.handleHealth)

	// MCP endpoints
	r.Get("/mcp/sse", s.mcp.HandleSSE)
	r.Post("/mcp/message", s.mcp.HandleMessage)

	return r
}

// DiscoverResponse matches PRD Section 9.4.1
type DiscoverResponse struct {
	ProtocolVersion string         `json:"protocol_version"`
	App             AppInfo        `json:"app"`
	Runtime         RuntimeInfo    `json:"runtime"`
	Primitives      PrimitivesInfo `json:"primitives"`
	ConstraintsURL  string         `json:"constraints_url"`
	ComposeURL      string         `json:"compose_url"`
	Authentication  AuthInfo       `json:"authentication"`
}

// AppInfo describes the application.
type AppInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	Publisher   string `json:"publisher,omitempty"`
}

// RuntimeInfo describes the runtime capabilities.
type RuntimeInfo struct {
	Version       string   `json:"version"`
	RenderTargets []string `json:"render_targets"`
	MaxDepth      int      `json:"max_composition_depth"`
	MaxPrimitives int      `json:"max_primitives_per_composition"`
}

// PrimitivesInfo summarises available primitives.
type PrimitivesInfo struct {
	Count   int                          `json:"count"`
	ListURL string                       `json:"list_url"`
	Summary []primitives.PrimitiveSummary `json:"summary"`
}

// AuthInfo describes authentication requirements.
type AuthInfo struct {
	Required bool     `json:"required"`
	Methods  []string `json:"methods,omitempty"`
	Scopes   []string `json:"scopes,omitempty"`
}

// handleDiscover returns the full discovery manifest including app info, runtime capabilities, and primitive summaries.
func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	prims := s.registry.List()
	summaries := make([]primitives.PrimitiveSummary, 0, len(prims))
	for _, p := range prims {
		summaries = append(summaries, p.ToSummary())
	}

	resp := DiscoverResponse{
		ProtocolVersion: "1.0.0",
		App: AppInfo{
			Name:        s.config.AppName,
			Version:     s.config.AppVersion,
			Description: s.config.AppDescription,
			Publisher:   s.config.Publisher,
		},
		Runtime: RuntimeInfo{
			Version:       "1.0.0",
			RenderTargets: s.config.RenderTargets,
			MaxDepth:      s.config.MaxDepth,
			MaxPrimitives: s.config.MaxPrimitives,
		},
		Primitives: PrimitivesInfo{
			Count:   len(prims),
			ListURL: "/.well-known/primitivelayers/primitives",
			Summary: summaries,
		},
		ConstraintsURL: "/.well-known/primitivelayers/constraints",
		ComposeURL:     "/.well-known/primitivelayers/compose",
		Authentication: AuthInfo{
			Required: false,
		},
	}

	w.Header().Set("Cache-Control", "max-age=300")
	respondJSON(w, resp)
}

// handleListPrimitives returns a paginated, optionally filtered list of registered primitives.
func (s *Server) handleListPrimitives(w http.ResponseWriter, r *http.Request) {
	prims := s.registry.List()

	// Filter by kind if specified
	kindFilter := r.URL.Query().Get("kind")
	if len(kindFilter) > 256 {
		respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "kind parameter too long"})
		return
	}
	if kindFilter != "" && !filterParamPattern.MatchString(kindFilter) {
		respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "kind parameter contains invalid characters"})
		return
	}
	if kindFilter != "" {
		filtered := make([]*primitives.Primitive, 0)
		for _, p := range prims {
			if string(p.Kind) == kindFilter {
				filtered = append(filtered, p)
			}
		}
		prims = filtered
	}

	// Filter by intent if specified
	intentFilter := r.URL.Query().Get("intent")
	if len(intentFilter) > 256 {
		respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "intent parameter too long"})
		return
	}
	if intentFilter != "" && !filterParamPattern.MatchString(intentFilter) {
		respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "intent parameter contains invalid characters"})
		return
	}
	if intentFilter != "" {
		filtered := make([]*primitives.Primitive, 0)
		for _, p := range prims {
			if p.Intent.Primary == intentFilter {
				filtered = append(filtered, p)
			}
		}
		prims = filtered
	}

	total := len(prims)

	// Pagination
	pageStr := r.URL.Query().Get("page")
	perPageStr := r.URL.Query().Get("per_page")

	page := 1
	if pageStr != "" {
		var err error
		page, err = strconv.Atoi(pageStr)
		if err != nil {
			respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid 'page' parameter: must be a number"})
			return
		}
	}

	perPage := 20
	if perPageStr != "" {
		var err error
		perPage, err = strconv.Atoi(perPageStr)
		if err != nil {
			respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid 'per_page' parameter: must be a number"})
			return
		}
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	// Clamp page to valid range
	totalPages := (total + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * perPage
	end := start + perPage
	if start >= len(prims) {
		prims = nil
	} else if end > len(prims) {
		prims = prims[start:]
	} else {
		prims = prims[start:end]
	}

	resp := map[string]interface{}{
		"primitives": prims,
		"total":      total,
		"page":       page,
		"per_page":   perPage,
	}

	respondJSON(w, resp)
}

// handleGetPrimitive returns the full definition of a single primitive by ID.
func (s *Server) handleGetPrimitive(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, ok := s.registry.Get(id)
	if !ok {
		respondJSONStatus(w, http.StatusNotFound, map[string]string{"error": "primitive not found"})
		return
	}

	resp := map[string]interface{}{
		"id":          p.ID,
		"version":     p.Version,
		"kind":        p.Kind,
		"intent":      p.Intent,
		"schema":      p.Schema,
		"constraints": p.Constraints,
		"metadata":    p.Metadata,
		"_links": map[string]string{
			"self":        "/.well-known/primitivelayers/primitives/" + url.PathEscape(p.ID),
			"schema":      "/.well-known/primitivelayers/primitives/" + url.PathEscape(p.ID) + "/schema",
			"constraints": "/.well-known/primitivelayers/constraints/" + url.PathEscape(p.ID),
			"versions":    "/.well-known/primitivelayers/primitives/" + url.PathEscape(p.ID) + "/versions",
		},
	}

	respondJSON(w, resp)
}

// handleGetPrimitiveSchema returns the JSON schema for a primitive's config.
func (s *Server) handleGetPrimitiveSchema(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, ok := s.registry.Get(id)
	if !ok {
		respondJSONStatus(w, http.StatusNotFound, map[string]string{"error": "primitive not found"})
		return
	}

	respondJSON(w, p.Schema)
}

// handleGetPrimitiveVersions returns the version history for a primitive.
func (s *Server) handleGetPrimitiveVersions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	versions := s.registry.ListVersions(id)
	if len(versions) == 0 {
		respondJSONStatus(w, http.StatusNotFound, map[string]string{"error": "primitive not found"})
		return
	}

	versionList := make([]map[string]interface{}, 0, len(versions))
	for _, v := range versions {
		versionList = append(versionList, map[string]interface{}{
			"version":    v.Version,
			"deprecated": v.Metadata != nil && v.Metadata.Deprecated,
		})
	}

	respondJSON(w, map[string]interface{}{
		"id":       id,
		"versions": versionList,
	})
}

// handleGetConstraints returns constraints for all registered primitives.
func (s *Server) handleGetConstraints(w http.ResponseWriter, r *http.Request) {
	prims := s.registry.List()
	constraints := make(map[string]interface{})

	for _, p := range prims {
		if p.Constraints != nil {
			constraints[p.ID] = p.Constraints
		}
	}

	respondJSON(w, map[string]interface{}{
		"constraints": constraints,
	})
}

// handleGetPrimitiveConstraints returns constraints for a specific primitive by ID.
func (s *Server) handleGetPrimitiveConstraints(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	p, ok := s.registry.Get(id)
	if !ok {
		respondJSONStatus(w, http.StatusNotFound, map[string]string{"error": "primitive not found"})
		return
	}

	if p.Constraints == nil {
		respondJSON(w, map[string]interface{}{
			"id":          id,
			"constraints": nil,
		})
		return
	}

	respondJSON(w, map[string]interface{}{
		"id":          id,
		"constraints": p.Constraints,
	})
}

// handleValidateComposition validates a composition tree against registered primitives and constraints.
func (s *Server) handleValidateComposition(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")
	if ct == "" || !strings.HasPrefix(ct, "application/json") {
		respondJSONStatus(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"})
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit
	var req compose.ValidateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	result := s.engine.Validate(r.Context(), req)
	respondJSON(w, result)
}

// handleRenderComposition renders a composition using a specified render target.
func (s *Server) handleRenderComposition(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")
	if ct == "" || !strings.HasPrefix(ct, "application/json") {
		respondJSONStatus(w, http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"})
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req render.RenderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	result, err := s.renderer.Render(req)
	if err != nil {
		respondJSONStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, result)
}

// handleHealth returns server health status and registered primitive count.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, map[string]interface{}{
		"status":     "ok",
		"primitives": s.registry.Count(),
	})
}

// respondJSON writes v as a JSON response with HTTP 200 status.
func respondJSON(w http.ResponseWriter, v interface{}) {
	respondJSONStatus(w, http.StatusOK, v)
}

// respondJSONStatus writes v as a JSON response with the given HTTP status code.
func respondJSONStatus(w http.ResponseWriter, status int, v interface{}) {
	buf, err := json.Marshal(v)
	if err != nil {
		log.Printf("json encode error: %v", err)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(buf)
}
