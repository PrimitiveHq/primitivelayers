// NOTE: This package is not currently used by any command. See internal/server/
// for the active discovery server used by cmd/pl and examples/dashboard.

// Deprecated: This package is not actively used. See internal/server/ instead.
package discovery

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"github.com/primitivelayers/primitivelayers/internal/composition"
)

// Server provides the discovery protocol endpoints.
type Server struct {
	logger   *zap.Logger
	resolver composition.PrimitiveResolver
	handler  *Handler
}

// NewServer creates a discovery server.
func NewServer(logger *zap.Logger, resolver composition.PrimitiveResolver) *Server {
	return &Server{
		logger:   logger,
		resolver: resolver,
		handler:  NewHandler(logger, resolver),
	}
}

// Routes registers discovery routes on the given router.
func (s *Server) Routes(r chi.Router) {
	r.Get("/primitives/manifest", s.handler.Manifest)
	r.Get("/primitives/discover", s.handler.Discover)
	r.Get("/primitives/{id}", s.handler.GetPrimitive)
}

// Handler returns the underlying handler for testing.
func (s *Server) GetHandler() http.Handler {
	r := chi.NewRouter()
	s.Routes(r)
	return r
}
