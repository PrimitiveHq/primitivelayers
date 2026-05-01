package composition

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

func TestCheckInstanceLimit_Exceeded(t *testing.T) {
	maxInst := 2
	prim := &model.Primitive{
		ID: "metric-card",
		Layout: &model.LayoutConstraint{
			MaxInstances: &maxInst,
		},
	}
	counts := map[string]int{"metric-card": 3}
	result := &model.ValidationResult{Valid: true}

	checkInstanceLimit(prim, counts, "$.children[0]", result)

	assert.False(t, result.Valid)
	assert.Len(t, result.Errors, 1)
	assert.Equal(t, "INSTANCE_LIMIT_EXCEEDED", result.Errors[0].Code)
}

func TestCheckInstanceLimit_Within(t *testing.T) {
	maxInst := 5
	prim := &model.Primitive{
		ID: "metric-card",
		Layout: &model.LayoutConstraint{
			MaxInstances: &maxInst,
		},
	}
	counts := map[string]int{"metric-card": 3}
	result := &model.ValidationResult{Valid: true}

	checkInstanceLimit(prim, counts, "$.children[0]", result)

	assert.True(t, result.Valid)
	assert.Empty(t, result.Errors)
}

func TestCheckConflicts_Detected(t *testing.T) {
	prim := &model.Primitive{
		ID: "bar-chart",
		Constraints: []model.ComposabilityConstraint{
			{Type: "conflicts", PrimitiveIDs: []string{"pie-chart"}},
		},
	}
	counts := map[string]int{"bar-chart": 1, "pie-chart": 1}
	result := &model.ValidationResult{Valid: true}

	checkConflicts(prim, counts, "$.children[0]", result)

	assert.False(t, result.Valid)
	assert.Len(t, result.Errors, 1)
	assert.Equal(t, "CONFLICT", result.Errors[0].Code)
}

func TestCheckConflicts_NoConflict(t *testing.T) {
	prim := &model.Primitive{
		ID: "bar-chart",
		Constraints: []model.ComposabilityConstraint{
			{Type: "conflicts", PrimitiveIDs: []string{"pie-chart"}},
		},
	}
	counts := map[string]int{"bar-chart": 1}
	result := &model.ValidationResult{Valid: true}

	checkConflicts(prim, counts, "$.children[0]", result)

	assert.True(t, result.Valid)
	assert.Empty(t, result.Errors)
}

func TestCheckLayoutConstraints_MinWidth(t *testing.T) {
	minW := 100
	prim := &model.Primitive{
		ID:     "card",
		Layout: &model.LayoutConstraint{MinWidth: &minW},
	}
	child := model.CompositionChild{
		PrimitiveID: "card",
		Position:    &model.LayoutPosition{Width: 50, Height: 200},
	}
	result := &model.ValidationResult{Valid: true}

	checkLayoutConstraints(prim, child, "$.children[0]", result)

	assert.False(t, result.Valid)
	assert.Equal(t, "LAYOUT_MIN_WIDTH", result.Errors[0].Code)
}

func TestVersionCompatible(t *testing.T) {
	assert.True(t, VersionCompatible("", "1.0.0"))
	assert.True(t, VersionCompatible("1.0.0", "1.0.0"))
	assert.True(t, VersionCompatible("1.0.0", "1.2.0"))
	assert.False(t, VersionCompatible("2.0.0", "1.0.0"))
}

func TestCheckComposability_MissingRequired(t *testing.T) {
	prim := &model.Primitive{
		ID: "detail-view",
		Constraints: []model.ComposabilityConstraint{
			{Type: "requires", PrimitiveIDs: []string{"header"}},
		},
	}
	comp := &model.Composition{
		Name: "test",
		Children: []model.CompositionChild{
			{PrimitiveID: "detail-view", InstanceID: "dv-1"},
		},
	}
	result := &model.ValidationResult{Valid: true}

	CheckComposability(prim, comp, "$.children[0]", result)

	assert.False(t, result.Valid)
	assert.Equal(t, "MISSING_REQUIRED", result.Errors[0].Code)
}
