package compose

import (
	"context"
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
)

func setupDeprecationRegistry() *primitives.Registry {
	reg := setupTestRegistry()

	reg.Register(&primitives.Primitive{
		ID:      "old-widget",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-old"},
		Metadata: &primitives.PrimitiveMetadata{
			Deprecated:    true,
			SunsetDate:    "2025-01-01",
			ReplacementID: "metric-card",
		},
	})

	reg.Register(&primitives.Primitive{
		ID:      "deprecated-no-sunset",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-deprecated"},
		Metadata: &primitives.PrimitiveMetadata{
			Deprecated:    true,
			ReplacementID: "metric-card",
		},
	})

	return reg
}

func TestValidateDeprecatedPrimitiveWarning(t *testing.T) {
	reg := setupDeprecationRegistry()
	engine := NewEngine(reg)

	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive: "deprecated-no-sunset",
			},
		},
	})

	assert.True(t, result.Valid)
	hasDeprecationWarning := false
	for _, w := range result.Warnings {
		if w.Code == ErrDeprecatedPrimitive {
			hasDeprecationWarning = true
		}
	}
	assert.True(t, hasDeprecationWarning, "Expected deprecation warning")
}

func TestValidateSunsetPrimitiveError(t *testing.T) {
	reg := setupDeprecationRegistry()
	engine := NewEngine(reg)

	// old-widget has sunset date 2025-01-01 which is in the past
	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive: "old-widget",
			},
		},
	})

	assert.False(t, result.Valid)
	hasSunsetError := false
	for _, err := range result.Errors {
		if err.Code == ErrSunsetPrimitive {
			hasSunsetError = true
		}
	}
	assert.True(t, hasSunsetError, "Expected sunset error")
}

func TestValidateNonDeprecatedPrimitive(t *testing.T) {
	reg := setupDeprecationRegistry()
	engine := NewEngine(reg)

	result := engine.Validate(context.Background(), ValidateRequest{
		Composition: CompositionTree{
			Root: PrimitiveInstance{
				Primitive: "layout-grid",
				Children: []ChildAssignment{
					{Slot: "default", Primitive: "metric-card"},
				},
			},
		},
	})

	assert.True(t, result.Valid)
	for _, w := range result.Warnings {
		assert.NotEqual(t, ErrDeprecatedPrimitive, w.Code)
	}
}
