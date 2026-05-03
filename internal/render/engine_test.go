package render

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestEngine() *Engine {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "layout-grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "arrange", Description: "Grid layout"},
		Metadata: &primitives.PrimitiveMetadata{DisplayName: "Grid Layout"},
	})
	reg.Register(&primitives.Primitive{
		ID:      "metric-card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display", Description: "Metric display"},
		Metadata: &primitives.PrimitiveMetadata{DisplayName: "Metric Card"},
	})

	composeEngine := compose.NewEngine(reg)
	return NewEngine(reg, composeEngine)
}

func makeTestTree() compose.CompositionTree {
	return compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "layout-grid",
			InstanceID: "grid_1",
			Config:     map[string]interface{}{"columns": float64(2)},
			Children: []compose.ChildAssignment{
				{
					Slot:       "default",
					Primitive:  "metric-card",
					InstanceID: "card_1",
					Config:     map[string]interface{}{"title": "Revenue"},
				},
			},
		},
		Metadata: &compose.CompositionMetadata{
			Name:        "Test Dashboard",
			Description: "A test composition",
		},
	}
}

func TestJSONTreeRender(t *testing.T) {
	engine := setupTestEngine()
	tree := makeTestTree()

	result, err := engine.Render(RenderRequest{
		Composition: tree,
		Target:      "json-tree",
	})

	require.NoError(t, err)
	assert.Equal(t, "json-tree", result.Target)
	assert.Equal(t, 2, result.Metadata.PrimitiveCount)
	assert.Equal(t, 1, result.Metadata.MaxDepth)

	output, ok := result.Output.(map[string]interface{})
	require.True(t, ok)
	treeOutput, ok := output["tree"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "layout-grid", treeOutput["primitive"])
	assert.Equal(t, "grid_1", treeOutput["instance_id"])
}

func TestHTMLRender(t *testing.T) {
	engine := setupTestEngine()
	tree := makeTestTree()

	result, err := engine.Render(RenderRequest{
		Composition: tree,
		Target:      "html",
	})

	require.NoError(t, err)
	assert.Equal(t, "html", result.Target)
	assert.Equal(t, 2, result.Metadata.PrimitiveCount)

	html, ok := result.Output.(string)
	require.True(t, ok)
	assert.Contains(t, html, "<!DOCTYPE html>")
	assert.Contains(t, html, "Test Dashboard")
	assert.Contains(t, html, "layout-grid")
	assert.Contains(t, html, "metric-card")
	assert.Contains(t, html, `data-primitive="layout-grid"`)
	assert.Contains(t, html, `data-slot="default"`)
}

func TestDefaultTarget(t *testing.T) {
	engine := setupTestEngine()
	tree := makeTestTree()

	result, err := engine.Render(RenderRequest{
		Composition: tree,
		// no target specified — should default to json-tree
	})

	require.NoError(t, err)
	assert.Equal(t, "json-tree", result.Target)
}

func TestUnknownTarget(t *testing.T) {
	engine := setupTestEngine()
	tree := makeTestTree()

	_, err := engine.Render(RenderRequest{
		Composition: tree,
		Target:      "xml",
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown render target")
}

func TestNilRoot(t *testing.T) {
	engine := setupTestEngine()

	_, err := engine.Render(RenderRequest{
		Composition: compose.CompositionTree{},
		Target:      "json-tree",
	})

	require.Error(t, err)
}

func TestListTargets(t *testing.T) {
	engine := setupTestEngine()
	targets := engine.ListTargets()
	assert.Contains(t, targets, "json-tree")
	assert.Contains(t, targets, "html")
}

func TestCustomRenderTarget(t *testing.T) {
	engine := setupTestEngine()

	// Register a custom target
	engine.RegisterTarget(&mockTarget{})

	targets := engine.ListTargets()
	assert.Contains(t, targets, "mock")

	tree := makeTestTree()
	result, err := engine.Render(RenderRequest{
		Composition: tree,
		Target:      "mock",
	})
	require.NoError(t, err)
	assert.Equal(t, "mock", result.Target)
	assert.Equal(t, "mocked", result.Output)
}

type mockTarget struct{}

func (m *mockTarget) Name() string { return "mock" }
func (m *mockTarget) Render(tree *compose.CompositionTree, registry *primitives.Registry) (*RenderResult, error) {
	return &RenderResult{
		Target:   "mock",
		Output:   "mocked",
		Metadata: RenderMeta{PrimitiveCount: 1},
	}, nil
}
