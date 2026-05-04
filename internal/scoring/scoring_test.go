package scoring

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
)

func setupScoringRegistry() *primitives.Registry {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "layout-grid", Version: "1.0.0", Kind: primitives.KindLayout,
		Intent:      primitives.Intent{Primary: "grid"},
		Constraints: &primitives.CompositionConstraints{CanContain: []string{"*"}},
	})
	reg.Register(&primitives.Primitive{
		ID: "metric-card", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "metric"},
	})
	return reg
}

func TestScoreSimpleComposition(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "metric-card"},
			},
		},
	}

	score := ScoreComposition(tree, setupScoringRegistry())
	assert.Equal(t, 2, score.PrimitiveCount)
	assert.Equal(t, 2, score.UniquePrimitives)
	assert.Equal(t, 2, score.Depth)
	assert.Equal(t, 1, score.Breadth)
	assert.Equal(t, "green", score.Rating)
}

func TestScoreComplexComposition(t *testing.T) {
	// Build a deeply nested tree
	children := make([]compose.ChildAssignment, 20)
	for i := range children {
		children[i] = compose.ChildAssignment{
			Slot:      "default",
			Primitive: "metric-card",
		}
	}

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
			Children:  children,
		},
	}

	score := ScoreComposition(tree, setupScoringRegistry())
	assert.Equal(t, 21, score.PrimitiveCount)
	assert.Equal(t, 20, score.Breadth)
	assert.Greater(t, score.Overall, 0.0)
}

func TestScoreEmptyComposition(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout-grid",
		},
	}

	score := ScoreComposition(tree, nil)
	assert.Equal(t, 1, score.PrimitiveCount)
	assert.Equal(t, 1, score.Depth)
	assert.Equal(t, "green", score.Rating)
}

func TestFormatCLI(t *testing.T) {
	score := &Score{
		Overall:            25.5,
		Rating:             "green",
		Depth:              3,
		Breadth:            4,
		PrimitiveCount:     10,
		UniquePrimitives:   5,
		UniqueRatio:        0.5,
		PipeDensity:        0.3,
		ConstraintCoverage: 0.8,
		NestingComplexity:  12.0,
	}

	output := FormatCLI(score)
	assert.Contains(t, output, "25.5/100")
	assert.Contains(t, output, "green")
	assert.Contains(t, output, "Depth:")
}
