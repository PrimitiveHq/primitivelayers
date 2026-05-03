// Package render implements the composition rendering engine with pluggable
// render targets. It takes a validated composition and produces rendered output
// in various formats (JSON-tree, HTML, Web Components).
package render

import (
	"fmt"
	"sync"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// RenderTarget is the interface that render target plugins must implement.
type RenderTarget interface {
	// Name returns the unique identifier for this render target.
	Name() string
	// Render takes a validated composition and returns the rendered output.
	Render(tree *compose.CompositionTree, registry *primitives.Registry) (*RenderResult, error)
}

// RenderRequest is the API request for the render endpoint.
type RenderRequest struct {
	Composition compose.CompositionTree `json:"composition"`
	Target      string                  `json:"target"`
	Options     map[string]interface{}  `json:"options,omitempty"`
}

// RenderResult is the API response from the render endpoint.
type RenderResult struct {
	Target   string      `json:"target"`
	Output   interface{} `json:"output"`
	Metadata RenderMeta  `json:"metadata"`
}

// RenderMeta contains metadata about the render operation.
type RenderMeta struct {
	PrimitiveCount int    `json:"primitive_count"`
	MaxDepth       int    `json:"max_depth"`
	CompositionID  string `json:"composition_id,omitempty"`
}

// Engine manages render targets and orchestrates rendering.
type Engine struct {
	targets  map[string]RenderTarget
	mu       sync.RWMutex
	registry *primitives.Registry
	composer *compose.Engine
}

// NewEngine creates a new render engine with the given registry and compose engine.
func NewEngine(registry *primitives.Registry, composer *compose.Engine) *Engine {
	e := &Engine{
		targets:  make(map[string]RenderTarget),
		registry: registry,
		composer: composer,
	}
	// Register built-in targets
	e.RegisterTarget(&JSONTreeTarget{})
	e.RegisterTarget(&HTMLTarget{})
	return e
}

// RegisterTarget adds a render target to the engine.
func (e *Engine) RegisterTarget(target RenderTarget) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.targets[target.Name()] = target
}

// ListTargets returns the names of all registered render targets.
func (e *Engine) ListTargets() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	names := make([]string, 0, len(e.targets))
	for name := range e.targets {
		names = append(names, name)
	}
	return names
}

// Render validates and renders a composition using the specified target.
func (e *Engine) Render(req RenderRequest) (*RenderResult, error) {
	if req.Target == "" {
		req.Target = "json-tree"
	}

	e.mu.RLock()
	target, ok := e.targets[req.Target]
	e.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("unknown render target: %s", req.Target)
	}

	return target.Render(&req.Composition, e.registry)
}
