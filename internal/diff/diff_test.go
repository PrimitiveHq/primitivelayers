package diff

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiffIdenticalCompositions(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
			},
		},
	}

	result := DiffCompositions(tree, tree)
	assert.Equal(t, 0, result.Summary.TotalChanges)
}

func TestDiffAddChild(t *testing.T) {
	old := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
			},
		},
	}
	new := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
				{Slot: "default", Primitive: "timeseries-chart"},
			},
		},
	}

	result := DiffCompositions(old, new)
	assert.Equal(t, 1, result.Summary.Additions)

	found := false
	for _, op := range result.Operations {
		if op.Type == OpAdd && op.Primitive == "timeseries-chart" {
			found = true
		}
	}
	assert.True(t, found, "Expected addition of timeseries-chart")
}

func TestDiffRemoveChild(t *testing.T) {
	old := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
				{Slot: "default", Primitive: "timeseries-chart"},
			},
		},
	}
	new := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
			},
		},
	}

	result := DiffCompositions(old, new)
	assert.Equal(t, 1, result.Summary.Removals)
}

func TestDiffModifyConfig(t *testing.T) {
	old := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "metric-card",
			Config:    map[string]interface{}{"metric": "revenue"},
		},
	}
	new := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "metric-card",
			Config:    map[string]interface{}{"metric": "users"},
		},
	}

	result := DiffCompositions(old, new)
	assert.Equal(t, 1, result.Summary.Modifications)
}

func TestDiffMoveChild(t *testing.T) {
	old := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card", InstanceID: "mc1"},
				{Slot: "default", Primitive: "metric-card", InstanceID: "mc2"},
				{Slot: "default", Primitive: "timeseries-chart", InstanceID: "tc1"},
			},
		},
	}
	// Move tc1 to position 0
	new := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "timeseries-chart", InstanceID: "tc1"},
				{Slot: "default", Primitive: "metric-card", InstanceID: "mc1"},
			},
		},
	}

	result := DiffCompositions(old, new)
	// Should detect moves for reordered children and removal of mc2
	assert.Greater(t, result.Summary.TotalChanges, 0, "Expected changes")
}

func TestRenderMarkdown(t *testing.T) {
	result := &DiffResult{
		Operations: []DiffOp{
			{Type: OpAdd, Path: "$.root.children[1]", Primitive: "chart"},
			{Type: OpRemove, Path: "$.root.children[0]", Primitive: "old-widget"},
		},
		Summary: DiffSummary{Additions: 1, Removals: 1, TotalChanges: 2},
		OldHash: "abc123",
		NewHash: "def456",
	}

	md := RenderMarkdown(result)
	assert.Contains(t, md, "📐 Composition Diff")
	assert.Contains(t, md, "2 change(s)")
	assert.Contains(t, md, "+ [chart]")
	assert.Contains(t, md, "- [old-widget]")
}

func TestPRComment(t *testing.T) {
	result := &DiffResult{
		Operations: []DiffOp{
			{Type: OpAdd, Path: "$.root.children[0]", Primitive: "card"},
		},
		Summary: DiffSummary{Additions: 1, TotalChanges: 1},
		OldHash: "aaa",
		NewHash: "bbb",
	}

	comment := PRComment(result, "dashboard")
	require.Contains(t, comment, "PrimitiveLayers Composition Review")
	assert.Contains(t, comment, "dashboard")
	assert.Contains(t, comment, "pl diff --pr")
}
