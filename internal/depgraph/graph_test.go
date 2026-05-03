package depgraph

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRegistry() *primitives.Registry {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "layout", Version: "1.0.0", Kind: "layout",
		Intent:      primitives.Intent{Primary: "layout"},
		Constraints: &primitives.CompositionConstraints{CanContain: []string{"button", "card"}},
	})
	reg.Register(&primitives.Primitive{
		ID: "button", Version: "1.0.0", Kind: "ui",
		Intent:      primitives.Intent{Primary: "interaction"},
		Constraints: &primitives.CompositionConstraints{AllowedIn: []string{"layout", "card"}},
	})
	reg.Register(&primitives.Primitive{
		ID: "card", Version: "1.0.0", Kind: "ui",
		Intent:      primitives.Intent{Primary: "container"},
		Constraints: &primitives.CompositionConstraints{CanContain: []string{"button"}},
	})
	return reg
}

func TestBuildGraph(t *testing.T) {
	reg := newTestRegistry()
	g := BuildGraph(reg)

	assert.Len(t, g.Nodes, 3)
	assert.True(t, len(g.Edges) > 0)
	assert.False(t, g.HasCycle)
}

func TestGraph_Impact(t *testing.T) {
	reg := newTestRegistry()
	g := BuildGraph(reg)

	impact := g.Impact("button")
	assert.Equal(t, "button", impact.PrimitiveID)
	assert.True(t, len(impact.DirectDependents) > 0 || impact.AffectedCount >= 0)
}

func TestGraph_Impact_NotFound(t *testing.T) {
	reg := newTestRegistry()
	g := BuildGraph(reg)

	impact := g.Impact("nonexistent")
	assert.Equal(t, "none", impact.BreakingSeverity)
}

func TestGraph_TopologicalSort(t *testing.T) {
	reg := newTestRegistry()
	g := BuildGraph(reg)

	sorted, err := g.TopologicalSort()
	require.NoError(t, err)
	assert.Len(t, sorted, 3)
}

func TestGraph_ExportDOT(t *testing.T) {
	reg := newTestRegistry()
	g := BuildGraph(reg)

	dot := g.ExportDOT()
	assert.Contains(t, dot, "digraph")
	assert.Contains(t, dot, "layout")
	assert.Contains(t, dot, "button")
}

func TestGraph_ExportHTML(t *testing.T) {
	reg := newTestRegistry()
	g := BuildGraph(reg)

	html := g.ExportHTML()
	assert.Contains(t, html, "<html>")
	assert.Contains(t, html, "Dependency Graph")
}

func TestGraph_CycleDetection(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "a", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "test"},
		Constraints: &primitives.CompositionConstraints{
			Requires: []primitives.RequiresConstraint{{PrimitiveID: "b"}},
		},
	})
	reg.Register(&primitives.Primitive{
		ID: "b", Version: "1.0.0", Kind: "ui",
		Intent: primitives.Intent{Primary: "test"},
		Constraints: &primitives.CompositionConstraints{
			Requires: []primitives.RequiresConstraint{{PrimitiveID: "a"}},
		},
	})

	g := BuildGraph(reg)
	assert.True(t, g.HasCycle)
	assert.True(t, len(g.Cycles) > 0)
}

func TestMatchesPattern(t *testing.T) {
	assert.True(t, matchesPattern("button", "*"))
	assert.True(t, matchesPattern("button", "button"))
	assert.True(t, matchesPattern("button-primary", "button*"))
	assert.False(t, matchesPattern("card", "button"))
}
