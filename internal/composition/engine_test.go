package composition

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/primitivelayers/primitivelayers/internal/model"
	"github.com/primitivelayers/primitivelayers/internal/schema"
)

type mockResolver struct {
	primitives map[string]*model.Primitive
}

func (m *mockResolver) GetPrimitive(id string) (*model.Primitive, bool) {
	p, ok := m.primitives[id]
	return p, ok
}

func (m *mockResolver) GetPrimitiveVersion(id, version string) (*model.Primitive, bool) {
	p, ok := m.primitives[id]
	if ok && p.Version == version {
		return p, true
	}
	return nil, false
}

func newTestResolver() *mockResolver {
	return &mockResolver{
		primitives: map[string]*model.Primitive{
			"metric-card": {
				ID:      "metric-card",
				Name:    "Metric Card",
				Type:    model.PrimitiveTypeUI,
				Version: "1.0.0",
				Input: model.InputSchema{
					Properties: map[string]model.SchemaProperty{
						"title": {Type: "string"},
						"value": {Type: "number"},
					},
					Required: []string{"title", "value"},
				},
			},
			"line-chart": {
				ID:      "line-chart",
				Name:    "Line Chart",
				Type:    model.PrimitiveTypeUI,
				Version: "1.0.0",
				Input: model.InputSchema{
					Properties: map[string]model.SchemaProperty{
						"series": {Type: "array"},
					},
				},
			},
			"bar-chart": {
				ID:      "bar-chart",
				Name:    "Bar Chart",
				Type:    model.PrimitiveTypeUI,
				Version: "1.0.0",
				Input: model.InputSchema{
					Properties: map[string]model.SchemaProperty{
						"data": {Type: "array"},
					},
				},
				Constraints: []model.ComposabilityConstraint{
					{Type: "conflicts", PrimitiveIDs: []string{"pie-chart"}},
				},
			},
		},
	}
}

func TestEngine_ValidateEmptyComposition(t *testing.T) {
	engine := NewEngine(newTestResolver(), schema.NewValidator())
	comp := &model.Composition{Name: "test"}

	result := engine.Validate(comp)
	assert.True(t, result.Valid)
	assert.Len(t, result.Warnings, 1)
	assert.Equal(t, "EMPTY_COMPOSITION", result.Warnings[0].Code)
}

func TestEngine_ValidateValidComposition(t *testing.T) {
	engine := NewEngine(newTestResolver(), schema.NewValidator())
	comp := &model.Composition{
		Name: "Dashboard",
		Children: []model.CompositionChild{
			{
				PrimitiveID: "metric-card",
				InstanceID:  "mc-1",
				Config: map[string]interface{}{
					"title": "Revenue",
					"value": float64(42),
				},
			},
			{
				PrimitiveID: "line-chart",
				InstanceID:  "lc-1",
			},
		},
	}

	result := engine.Validate(comp)
	assert.True(t, result.Valid)
	assert.Empty(t, result.Errors)
}

func TestEngine_ValidateMissingPrimitive(t *testing.T) {
	engine := NewEngine(newTestResolver(), schema.NewValidator())
	comp := &model.Composition{
		Name: "Dashboard",
		Children: []model.CompositionChild{
			{PrimitiveID: "nonexistent", InstanceID: "x"},
		},
	}

	result := engine.Validate(comp)
	assert.False(t, result.Valid)
	require.Len(t, result.Errors, 1)
	assert.Equal(t, "PRIMITIVE_NOT_FOUND", result.Errors[0].Code)
}

func TestEngine_ValidateMissingName(t *testing.T) {
	engine := NewEngine(newTestResolver(), schema.NewValidator())
	comp := &model.Composition{
		Children: []model.CompositionChild{
			{PrimitiveID: "metric-card", InstanceID: "mc-1"},
		},
	}

	result := engine.Validate(comp)
	assert.False(t, result.Valid)
	assert.Equal(t, "MISSING_NAME", result.Errors[0].Code)
}
