package inference

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/stretchr/testify/assert"
)

func makeComposition(root string, children ...string) *compose.CompositionTree {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: root},
	}
	for _, c := range children {
		tree.Root.Children = append(tree.Root.Children, compose.ChildAssignment{
			Slot:      "default",
			Primitive: c,
		})
	}
	return tree
}

func TestAnalyzeFindsParentChildPatterns(t *testing.T) {
	compositions := []*compose.CompositionTree{
		makeComposition("layout-grid", "metric-card", "chart"),
		makeComposition("layout-grid", "metric-card", "table"),
		makeComposition("layout-grid", "metric-card"),
	}

	engine := NewEngine()
	result := engine.Analyze(compositions)

	assert.Equal(t, 3, result.Summary.CompositionsAnalyzed)
	assert.Greater(t, result.Summary.PatternsFound, 0)

	// Should find layout-grid->metric-card pattern (3/3 = 100%)
	found := false
	for _, p := range result.Patterns {
		if p.Type == PatternParentChild && p.Subject == "layout-grid" && p.Object == "metric-card" {
			found = true
			assert.Equal(t, 3, p.Frequency)
			assert.Equal(t, 1.0, p.Confidence)
		}
	}
	assert.True(t, found, "Expected layout-grid->metric-card pattern")
}

func TestAnalyzeFindsCoOccurrencePatterns(t *testing.T) {
	compositions := []*compose.CompositionTree{
		makeComposition("layout-grid", "metric-card", "data-source"),
		makeComposition("layout-stack", "metric-card", "data-source"),
		makeComposition("layout-grid", "metric-card", "data-source"),
	}

	engine := NewEngine()
	result := engine.Analyze(compositions)

	found := false
	for _, p := range result.Patterns {
		if p.Type == PatternCoOccurrence && p.Subject == "data-source" && p.Object == "metric-card" {
			found = true
		}
		if p.Type == PatternCoOccurrence && p.Subject == "metric-card" && p.Object == "data-source" {
			found = true
		}
	}
	assert.True(t, found, "Expected co-occurrence pattern")
}

func TestAnalyzeGeneratesSuggestions(t *testing.T) {
	compositions := []*compose.CompositionTree{
		makeComposition("layout-grid", "metric-card"),
		makeComposition("layout-grid", "metric-card"),
		makeComposition("layout-grid", "metric-card"),
	}

	engine := NewEngine()
	result := engine.Analyze(compositions)

	assert.Greater(t, result.Summary.SuggestionsGenerated, 0)

	foundAllowedIn := false
	for _, s := range result.Suggestions {
		if s.PrimitiveID == "metric-card" && s.ConstraintType == "allowed_in" {
			foundAllowedIn = true
		}
	}
	assert.True(t, foundAllowedIn, "Expected allowed_in suggestion for metric-card")
}

func TestAnalyzeEmptyInput(t *testing.T) {
	engine := NewEngine()
	result := engine.Analyze(nil)
	assert.Equal(t, 0, result.Summary.CompositionsAnalyzed)
	assert.Empty(t, result.Patterns)
	assert.Empty(t, result.Suggestions)
}

func TestMinFrequencyFilter(t *testing.T) {
	compositions := []*compose.CompositionTree{
		makeComposition("layout-grid", "metric-card"),
	}

	engine := NewEngine()
	engine.SetMinFrequency(2)
	result := engine.Analyze(compositions)

	// Single composition shouldn't meet min frequency of 2
	for _, p := range result.Patterns {
		assert.GreaterOrEqual(t, p.Frequency, 2)
	}
}
