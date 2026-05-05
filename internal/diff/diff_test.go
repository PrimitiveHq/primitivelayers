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

// --- Additional tests for diffDataPipes ---

func TestDiffDataPipes_PipeAdded(t *testing.T) {
	old := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}
	newTree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
		DataPipes: []compose.DataPipe{
			{
				From: compose.PipeEndpoint{InstanceID: "a", Port: "out"},
				To:   compose.PipeEndpoint{InstanceID: "b", Port: "in"},
			},
		},
	}

	result := DiffCompositions(old, newTree)
	found := false
	for _, op := range result.Operations {
		if op.Type == OpAdd && op.Path == "$.data_pipes" {
			found = true
		}
	}
	assert.True(t, found, "Expected pipe addition")
}

func TestDiffDataPipes_PipeRemoved(t *testing.T) {
	old := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
		DataPipes: []compose.DataPipe{
			{
				From: compose.PipeEndpoint{InstanceID: "a", Port: "out"},
				To:   compose.PipeEndpoint{InstanceID: "b", Port: "in"},
			},
		},
	}
	newTree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}

	result := DiffCompositions(old, newTree)
	found := false
	for _, op := range result.Operations {
		if op.Type == OpRemove && op.Path == "$.data_pipes" {
			found = true
		}
	}
	assert.True(t, found, "Expected pipe removal")
}

func TestDiffDataPipes_IdenticalPipes(t *testing.T) {
	pipes := []compose.DataPipe{
		{
			From: compose.PipeEndpoint{InstanceID: "a", Port: "out"},
			To:   compose.PipeEndpoint{InstanceID: "b", Port: "in"},
		},
	}
	ops := diffDataPipes(pipes, pipes)
	assert.Empty(t, ops)
}

func TestDiffDataPipes_EmptyBoth(t *testing.T) {
	ops := diffDataPipes(nil, nil)
	assert.Empty(t, ops)
}

func TestDiffDataPipes_EmptyOld(t *testing.T) {
	newPipes := []compose.DataPipe{
		{
			From: compose.PipeEndpoint{InstanceID: "x", Port: "out"},
			To:   compose.PipeEndpoint{InstanceID: "y", Port: "in"},
		},
	}
	ops := diffDataPipes(nil, newPipes)
	assert.Len(t, ops, 1)
	assert.Equal(t, OpAdd, ops[0].Type)
}

func TestDiffDataPipes_EmptyNew(t *testing.T) {
	oldPipes := []compose.DataPipe{
		{
			From: compose.PipeEndpoint{InstanceID: "x", Port: "out"},
			To:   compose.PipeEndpoint{InstanceID: "y", Port: "in"},
		},
	}
	ops := diffDataPipes(oldPipes, nil)
	assert.Len(t, ops, 1)
	assert.Equal(t, OpRemove, ops[0].Type)
}

// --- Additional tests for RenderMarkdown ---

func TestRenderMarkdown_ZeroChanges(t *testing.T) {
	result := &DiffResult{
		Summary: DiffSummary{TotalChanges: 0},
	}
	md := RenderMarkdown(result)
	assert.Contains(t, md, "No changes")
}

func TestRenderMarkdown_AllOpTypes(t *testing.T) {
	result := &DiffResult{
		Operations: []DiffOp{
			{Type: OpAdd, Path: "$.root.children[0]", Primitive: "widget"},
			{Type: OpRemove, Path: "$.root.children[1]", Primitive: "old-widget"},
			{Type: OpModify, Path: "$.root", Primitive: "card", Details: map[string]interface{}{"field": "config"}},
			{Type: OpMove, Path: "$.root.children[2]", Primitive: "mover", OldValue: "$.old", NewValue: "$.new"},
		},
		Summary: DiffSummary{
			Additions:     1,
			Removals:      1,
			Modifications: 1,
			Moves:         1,
			TotalChanges:  4,
		},
		OldHash: "aaa",
		NewHash: "bbb",
	}

	md := RenderMarkdown(result)
	assert.Contains(t, md, "4 change(s)")
	assert.Contains(t, md, "🟢 1 added")
	assert.Contains(t, md, "🔴 1 removed")
	assert.Contains(t, md, "🟡 1 modified")
	assert.Contains(t, md, "🔵 1 moved")
	assert.Contains(t, md, "+ [widget]")
	assert.Contains(t, md, "- [old-widget]")
	assert.Contains(t, md, "~ [card]")
	assert.Contains(t, md, "(config)")
	assert.Contains(t, md, "! [mover]")
	assert.Contains(t, md, "→")
}

func TestRenderMarkdown_DetailsFieldRendering(t *testing.T) {
	result := &DiffResult{
		Operations: []DiffOp{
			{Type: OpModify, Path: "$.root", Primitive: "p", Details: map[string]interface{}{"field": "primitive"}},
		},
		Summary: DiffSummary{Modifications: 1, TotalChanges: 1},
		OldHash: "x",
		NewHash: "y",
	}
	md := RenderMarkdown(result)
	assert.Contains(t, md, "(primitive)")
}

func TestRenderMarkdown_ModifyWithoutDetails(t *testing.T) {
	result := &DiffResult{
		Operations: []DiffOp{
			{Type: OpModify, Path: "$.root", Primitive: "p"},
		},
		Summary: DiffSummary{Modifications: 1, TotalChanges: 1},
		OldHash: "x",
		NewHash: "y",
	}
	md := RenderMarkdown(result)
	assert.Contains(t, md, "~ [p] $.root")
	assert.NotContains(t, md, "()")
}

func TestRenderMarkdown_HashDisplay(t *testing.T) {
	result := &DiffResult{
		Operations: []DiffOp{{Type: OpAdd, Path: "$.x", Primitive: "p"}},
		Summary:    DiffSummary{Additions: 1, TotalChanges: 1},
		OldHash:    "hash_old",
		NewHash:    "hash_new",
	}
	md := RenderMarkdown(result)
	assert.Contains(t, md, "hash_old")
	assert.Contains(t, md, "hash_new")
}
