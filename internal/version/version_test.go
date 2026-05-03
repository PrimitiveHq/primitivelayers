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

func TestDetectChangesRemovedInputPort(t *testing.T) {
	old := &primitives.Primitive{
		ID: "widget", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "render-widget"},
		Schema: primitives.PrimitiveSchema{
			InputPorts: []primitives.Port{
				{Name: "data", DataType: "object"},
				{Name: "config", DataType: "object"},
			},
		},
	}

	new := &primitives.Primitive{
		ID: "widget", Version: "2.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "render-widget"},
		Schema: primitives.PrimitiveSchema{
			InputPorts: []primitives.Port{
				{Name: "data", DataType: "object"},
			},
		},
	}

	changes := DetectChanges(old, new)
	assert.Len(t, changes, 1)
	assert.Equal(t, ChangeMajor, changes[0].Type)
	assert.Contains(t, changes[0].Description, "config")
	assert.Equal(t, "schema.input_ports", changes[0].Path)
}

func TestDetectChangesRemovedOutputPort(t *testing.T) {
	old := &primitives.Primitive{
		ID: "api", Version: "1.0.0", Kind: primitives.KindDataSource,
		Intent: primitives.Intent{Primary: "fetch-data"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{
				{Name: "result", DataType: "object"},
				{Name: "error", DataType: "string"},
			},
		},
	}

	new := &primitives.Primitive{
		ID: "api", Version: "2.0.0", Kind: primitives.KindDataSource,
		Intent: primitives.Intent{Primary: "fetch-data"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{
				{Name: "result", DataType: "object"},
			},
		},
	}

	changes := DetectChanges(old, new)
	assert.Len(t, changes, 1)
	assert.Equal(t, ChangeMajor, changes[0].Type)
	assert.Contains(t, changes[0].Description, "error")
	assert.Equal(t, "schema.output_ports", changes[0].Path)
}

func TestDetectChangesRemovedEvent(t *testing.T) {
	old := &primitives.Primitive{
		ID: "button", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "user-action"},
		Schema: primitives.PrimitiveSchema{
			Events: []primitives.EventDeclaration{
				{Name: "click"},
				{Name: "hover"},
			},
		},
	}

	new := &primitives.Primitive{
		ID: "button", Version: "2.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "user-action"},
		Schema: primitives.PrimitiveSchema{
			Events: []primitives.EventDeclaration{
				{Name: "click"},
			},
		},
	}

	changes := DetectChanges(old, new)
	assert.Len(t, changes, 1)
	assert.Equal(t, ChangeMajor, changes[0].Type)
	assert.Contains(t, changes[0].Description, "hover")
	assert.Equal(t, "schema.events", changes[0].Path)
}

func TestDetectChangesNarrowedAllowedIn(t *testing.T) {
	old := &primitives.Primitive{
		ID: "sidebar", Version: "1.0.0", Kind: primitives.KindUI,
		Intent:      primitives.Intent{Primary: "show-sidebar"},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"dashboard", "admin-panel", "settings"},
		},
	}

	new := &primitives.Primitive{
		ID: "sidebar", Version: "2.0.0", Kind: primitives.KindUI,
		Intent:      primitives.Intent{Primary: "show-sidebar"},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"dashboard"},
		},
	}

	changes := DetectChanges(old, new)
	majorCount := 0
	for _, c := range changes {
		if c.Type == ChangeMajor {
			majorCount++
		}
	}
	assert.Equal(t, 2, majorCount) // admin-panel and settings removed
	assert.Equal(t, ChangeMajor, RecommendedBump(changes))
}

func TestDetectChangesExpandedAllowedIn(t *testing.T) {
	old := &primitives.Primitive{
		ID: "sidebar", Version: "1.0.0", Kind: primitives.KindUI,
		Intent:      primitives.Intent{Primary: "show-sidebar"},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"dashboard"},
		},
	}

	new := &primitives.Primitive{
		ID: "sidebar", Version: "1.1.0", Kind: primitives.KindUI,
		Intent:      primitives.Intent{Primary: "show-sidebar"},
		Constraints: &primitives.CompositionConstraints{
			AllowedIn: []string{"dashboard", "admin-panel"},
		},
	}

	changes := DetectChanges(old, new)
	assert.Len(t, changes, 1)
	assert.Equal(t, ChangeMinor, changes[0].Type)
	assert.Contains(t, changes[0].Description, "admin-panel")
	assert.Equal(t, ChangeMinor, RecommendedBump(changes))
}

func TestDetectChangesIntentDescriptionOnly(t *testing.T) {
	old := &primitives.Primitive{
		ID: "card", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-card", Description: "Shows a card"},
		Schema: primitives.PrimitiveSchema{},
	}

	new := &primitives.Primitive{
		ID: "card", Version: "1.0.1", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "display-card", Description: "Shows a styled card"},
		Schema: primitives.PrimitiveSchema{},
	}

	changes := DetectChanges(old, new)
	assert.Len(t, changes, 1)
	assert.Equal(t, ChangePatch, changes[0].Type)
	assert.Equal(t, ChangePatch, RecommendedBump(changes))
}

func TestDetectChangesAddedOutputPort(t *testing.T) {
	old := &primitives.Primitive{
		ID: "api", Version: "1.0.0", Kind: primitives.KindDataSource,
		Intent: primitives.Intent{Primary: "fetch-data"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{
				{Name: "result", DataType: "object"},
			},
		},
	}

	new := &primitives.Primitive{
		ID: "api", Version: "1.1.0", Kind: primitives.KindDataSource,
		Intent: primitives.Intent{Primary: "fetch-data"},
		Schema: primitives.PrimitiveSchema{
			OutputPorts: []primitives.Port{
				{Name: "result", DataType: "object"},
				{Name: "metadata", DataType: "object"},
			},
		},
	}

	changes := DetectChanges(old, new)
	assert.Len(t, changes, 1)
	assert.Equal(t, ChangeMinor, changes[0].Type)
	assert.Contains(t, changes[0].Description, "metadata")
}
