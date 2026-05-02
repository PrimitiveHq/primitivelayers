// NOTE: This package is not currently used by any command. See internal/server/
// for the active discovery server used by cmd/pl and examples/dashboard.
// This package defines a full REST API combining discovery, composition, and
// registry endpoints using chi and zap, but no cmd/ entry point wires it up.

// Deprecated: This package is not actively used. See internal/server/ instead.
package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"github.com/primitivelayers/primitivelayers/internal/composition"
	"github.com/primitivelayers/primitivelayers/internal/discovery"
	"github.com/primitivelayers/primitivelayers/internal/registry"
	"github.com/primitivelayers/primitivelayers/internal/schema"
)

// Server is the main HTTP server that combines all endpoint groups.
type Server struct {
	logger   *zap.Logger
	router   chi.Router
	registry *registry.Service
	engine   *composition.Engine
}

// NewServer wires up all sub-systems and returns the HTTP server.
func NewServer(logger *zap.Logger, reg *registry.Service) *Server {
	sv := schema.NewValidator()
	engine := composition.NewEngine(reg, sv)
	applyHandler := composition.NewApplyHandler(engine)
	discoverySrv := discovery.NewServer(logger, reg)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	// WARNING: RealIP trusts X-Forwarded-For/X-Real-IP headers. Only safe
	// behind a trusted reverse proxy that overwrites these headers.
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Heartbeat("/healthz"))

	// Discovery
	discoverySrv.Routes(r)

	// Composition
	r.Post("/primitives/compose", applyHandler.HandleCompose)
	r.Post("/primitives/validate", applyHandler.HandleValidate)

	// Registry
	h := NewHandlers(logger, reg)
	r.Route("/registry", func(sub chi.Router) {
		sub.Get("/sets", h.ListSets)
		sub.Get("/sets/{id}", h.GetSet)
		sub.Post("/sets", h.PublishSet)
		sub.Get("/primitives", h.ListPrimitives)
	})

	// Health
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return &Server{
		logger:   logger,
		router:   r,
		registry: reg,
		engine:   engine,
	}
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

// Handler returns the underlying http.Handler.
func (s *Server) Handler() http.Handler {
	return s.router
}
