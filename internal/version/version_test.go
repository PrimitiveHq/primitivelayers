package version

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
)

func TestDetectChangesAddOptionalProperty(t *testing.T) {
	old := &primitives.Primitive{
		ID: "metric-card", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-single-metric"},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type":     "object",
				"required": []interface{}{"metric"},
				"properties": map[string]interface{}{
					"metric": map[string]interface{}{"type": "string"},
				},
			},
		},
	}

	new := &primitives.Primitive{
		ID: "metric-card", Version: "1.1.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-single-metric"},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type":     "object",
				"required": []interface{}{"metric"},
				"properties": map[string]interface{}{
					"metric":         map[string]interface{}{"type": "string"},
					"show_sparkline": map[string]interface{}{"type": "boolean"},
				},
			},
		},
	}

	changes := DetectChanges(old, new)
	assert.Len(t, changes, 1)
	assert.Equal(t, ChangeMinor, changes[0].Type)
	assert.Equal(t, ChangeMinor, RecommendedBump(changes))
}

func TestDetectChangesRemoveProperty(t *testing.T) {
	old := &primitives.Primitive{
		ID: "metric-card", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-single-metric"},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"metric": map[string]interface{}{"type": "string"},
					"format": map[string]interface{}{"type": "string"},
				},
			},
		},
	}

	new := &primitives.Primitive{
		ID: "metric-card", Version: "2.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-single-metric"},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"metric": map[string]interface{}{"type": "string"},
				},
			},
		},
	}

	changes := DetectChanges(old, new)
	assert.Equal(t, ChangeMajor, RecommendedBump(changes))
}

func TestDetectChangesNewEvent(t *testing.T) {
	old := &primitives.Primitive{
		ID: "metric-card", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-single-metric"},
		Schema: primitives.PrimitiveSchema{},
	}

	new := &primitives.Primitive{
		ID: "metric-card", Version: "1.1.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-single-metric"},
		Schema: primitives.PrimitiveSchema{
			Events: []primitives.EventDeclaration{
				{Name: "metric-click"},
			},
		},
	}

	changes := DetectChanges(old, new)
	assert.Equal(t, ChangeMinor, RecommendedBump(changes))
}

func TestDetectChangesIntentChange(t *testing.T) {
	old := &primitives.Primitive{
		ID: "metric-card", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-single-metric"},
		Schema: primitives.PrimitiveSchema{},
	}

	new := &primitives.Primitive{
		ID: "metric-card", Version: "2.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-multi-metric"},
		Schema: primitives.PrimitiveSchema{},
	}

	changes := DetectChanges(old, new)
	assert.Equal(t, ChangeMajor, RecommendedBump(changes))
}
