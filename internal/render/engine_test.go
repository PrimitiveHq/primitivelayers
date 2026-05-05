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

// --- Additional tests for renderHTMLChild ---

func TestRenderHTMLChild_UnknownPrimitiveKind(t *testing.T) {
	engine := setupTestEngine()
	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "unknown-widget", Config: map[string]interface{}{"x": "y"}},
			},
		},
	}

	result, err := engine.Render(RenderRequest{Composition: tree, Target: "html"})
	require.NoError(t, err)
	htmlOutput := result.Output.(string)
	assert.Contains(t, htmlOutput, "pl-unknown")
	assert.Contains(t, htmlOutput, "unknown-widget")
}

func TestRenderHTMLChild_DeeplyNested(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{ID: "a", Version: "1.0.0", Kind: primitives.KindLayout, Intent: primitives.Intent{Primary: "arrange"}})
	reg.Register(&primitives.Primitive{ID: "b", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "display"}})
	reg.Register(&primitives.Primitive{ID: "c", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "display"}})
	reg.Register(&primitives.Primitive{ID: "d", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "display"}})

	composeEngine := compose.NewEngine(reg)
	engine := NewEngine(reg, composeEngine)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "a",
			Children: []compose.ChildAssignment{
				{
					Slot: "s1", Primitive: "b",
					Children: []compose.ChildAssignment{
						{
							Slot: "s2", Primitive: "c",
							Children: []compose.ChildAssignment{
								{Slot: "s3", Primitive: "d"},
							},
						},
					},
				},
			},
		},
	}

	result, err := engine.Render(RenderRequest{Composition: tree, Target: "html"})
	require.NoError(t, err)
	assert.Equal(t, 4, result.Metadata.PrimitiveCount)
	assert.Equal(t, 3, result.Metadata.MaxDepth)
}

func TestRenderHTMLChild_EmptyConfig(t *testing.T) {
	engine := setupTestEngine()
	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card", Config: map[string]interface{}{}},
			},
		},
	}

	result, err := engine.Render(RenderRequest{Composition: tree, Target: "html"})
	require.NoError(t, err)
	assert.Contains(t, result.Output.(string), "metric-card")
}

func TestRenderHTMLChild_SpecialCharsInName(t *testing.T) {
	engine := setupTestEngine()
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{ID: "my<widget>", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "test"}})
	composeEngine := compose.NewEngine(reg)
	eng := NewEngine(reg, composeEngine)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "my<widget>",
		},
	}

	result, err := eng.Render(RenderRequest{Composition: tree, Target: "html"})
	require.NoError(t, err)
	htmlOutput := result.Output.(string)
	assert.Contains(t, htmlOutput, "my&lt;widget&gt;")
	_ = engine
}

func TestRenderHTMLChild_WithVersionAndInstanceID(t *testing.T) {
	engine := setupTestEngine()
	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card", Version: "2.0.0", InstanceID: "card-1"},
			},
		},
	}

	result, err := engine.Render(RenderRequest{Composition: tree, Target: "html"})
	require.NoError(t, err)
	htmlOutput := result.Output.(string)
	assert.Contains(t, htmlOutput, `data-version="2.0.0"`)
	assert.Contains(t, htmlOutput, `data-instance-id="card-1"`)
}

// --- Additional tests for renderJSONChild ---

func TestRenderJSONChild_UnknownPrimitive(t *testing.T) {
	engine := setupTestEngine()
	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "nonexistent-widget"},
			},
		},
	}

	result, err := engine.Render(RenderRequest{Composition: tree, Target: "json-tree"})
	require.NoError(t, err)
	output := result.Output.(map[string]interface{})
	treeData := output["tree"].(map[string]interface{})
	slots := treeData["slots"].(map[string][]map[string]interface{})
	child := slots["default"][0]
	assert.Equal(t, "nonexistent-widget", child["primitive"])
	_, hasKind := child["kind"]
	assert.False(t, hasKind)
}

func TestRenderJSONChild_DeeplyNested(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{ID: "root", Version: "1.0.0", Kind: primitives.KindLayout, Intent: primitives.Intent{Primary: "arrange"}})
	reg.Register(&primitives.Primitive{ID: "mid", Version: "1.0.0", Kind: primitives.KindLayout, Intent: primitives.Intent{Primary: "arrange"}})
	reg.Register(&primitives.Primitive{ID: "leaf", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "display"}})

	composeEngine := compose.NewEngine(reg)
	engine := NewEngine(reg, composeEngine)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "root",
			Children: []compose.ChildAssignment{
				{
					Slot: "default", Primitive: "mid",
					Children: []compose.ChildAssignment{
						{
							Slot: "inner", Primitive: "mid",
							Children: []compose.ChildAssignment{
								{Slot: "deep", Primitive: "leaf"},
							},
						},
					},
				},
			},
		},
	}

	result, err := engine.Render(RenderRequest{Composition: tree, Target: "json-tree"})
	require.NoError(t, err)
	assert.Equal(t, 4, result.Metadata.PrimitiveCount)
	assert.Equal(t, 3, result.Metadata.MaxDepth)
}

func TestRenderJSONChild_EmptyConfig(t *testing.T) {
	engine := setupTestEngine()
	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
			},
		},
	}

	result, err := engine.Render(RenderRequest{Composition: tree, Target: "json-tree"})
	require.NoError(t, err)
	output := result.Output.(map[string]interface{})
	treeData := output["tree"].(map[string]interface{})
	slots := treeData["slots"].(map[string][]map[string]interface{})
	child := slots["default"][0]
	assert.Nil(t, child["config"])
}

func TestRenderJSONChild_WithVersion(t *testing.T) {
	engine := setupTestEngine()
	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card", Version: "3.0.0"},
			},
		},
	}

	result, err := engine.Render(RenderRequest{Composition: tree, Target: "json-tree"})
	require.NoError(t, err)
	output := result.Output.(map[string]interface{})
	treeData := output["tree"].(map[string]interface{})
	slots := treeData["slots"].(map[string][]map[string]interface{})
	child := slots["default"][0]
	assert.Equal(t, "3.0.0", child["version"])
}

// --- Additional tests for sanitizeCSS ---

func TestSanitizeCSS(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello-world", "hello-world"},
		{"my_class", "my_class"},
		{"abc123", "abc123"},
		{"special!@#chars", "special---chars"},
		{"spaces here", "spaces-here"},
		{"dots.in.name", "dots-in-name"},
		{"", ""},
		{"A-Z_0-9", "A-Z_0-9"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, sanitizeCSS(tt.input))
		})
	}
}

func TestSanitizeCSS_Unicode(t *testing.T) {
	result := sanitizeCSS("über-widget")
	assert.Equal(t, "-ber-widget", result)
}
