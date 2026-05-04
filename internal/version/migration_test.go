package version

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateMigrationPlan(t *testing.T) {
	old := &primitives.Primitive{
		ID:      "metric-card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-metric"},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"properties": map[string]interface{}{
					"title": map[string]interface{}{"type": "string"},
				},
			},
		},
	}

	new := &primitives.Primitive{
		ID:      "metric-card",
		Version: "1.1.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display-metric"},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"properties": map[string]interface{}{
					"title":    map[string]interface{}{"type": "string"},
					"subtitle": map[string]interface{}{"type": "string"},
				},
			},
			OutputPorts: []primitives.Port{{Name: "selected", DataType: "string"}},
		},
	}

	changes := DetectChanges(old, new)
	plan := GenerateMigrationPlan(changes, "metric-card", "1.0.0", "1.1.0")

	assert.Equal(t, "metric-card", plan.PrimitiveID)
	assert.Equal(t, "1.0.0", plan.FromVersion)
	assert.Equal(t, "1.1.0", plan.ToVersion)
	assert.False(t, plan.Breaking)
	assert.True(t, plan.AutoMigratable)
	assert.True(t, len(plan.Transformations) > 0)
}

func TestGenerateMigrationPlan_Breaking(t *testing.T) {
	old := &primitives.Primitive{
		ID:      "chart",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "visualize-data"},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"properties": map[string]interface{}{
					"title": map[string]interface{}{"type": "string"},
					"color": map[string]interface{}{"type": "string"},
				},
			},
			InputPorts: []primitives.Port{{Name: "data"}},
		},
	}

	new := &primitives.Primitive{
		ID:      "chart",
		Version: "2.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "visualize-data"},
		Schema: primitives.PrimitiveSchema{
			Config: map[string]interface{}{
				"properties": map[string]interface{}{
					"title": map[string]interface{}{"type": "string"},
				},
			},
		},
	}

	changes := DetectChanges(old, new)
	plan := GenerateMigrationPlan(changes, "chart", "1.0.0", "2.0.0")

	assert.True(t, plan.Breaking)
	assert.Equal(t, "chart", plan.PrimitiveID)
}

func TestMigrate_DryRun(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "dashboard",
			Config:    map[string]interface{}{"layout": "grid"},
			Children: []compose.ChildAssignment{
				{
					Slot:      "content",
					Primitive: "metric-card",
					Config:    map[string]interface{}{"title": "Revenue"},
				},
			},
		},
	}

	plan := &MigrationPlan{
		PrimitiveID: "metric-card",
		FromVersion: "1.0.0",
		ToVersion:   "1.1.0",
		Transformations: []FieldTransformation{
			{
				Type:         TransformDefaultFill,
				Path:         "subtitle",
				DefaultValue: "",
				Description:  "Added optional config property subtitle",
			},
		},
	}

	result := Migrate(tree, plan, true)
	assert.True(t, result.Success)
	assert.True(t, result.DryRun)
	assert.Equal(t, 1, result.Applied)
}

func TestMigrate_AppliesTransformations(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "metric-card",
			Config:    map[string]interface{}{"title": "Test"},
		},
	}

	plan := &MigrationPlan{
		PrimitiveID: "metric-card",
		Transformations: []FieldTransformation{
			{
				Type:         TransformDefaultFill,
				Path:         "color",
				DefaultValue: "blue",
			},
		},
	}

	result := Migrate(tree, plan, false)
	assert.True(t, result.Success)
	assert.Equal(t, 1, result.Applied)
	assert.Equal(t, "blue", result.After.Root.Config["color"])
}

func TestSaveAndLoadMigrationPlan(t *testing.T) {
	plan := &MigrationPlan{
		PrimitiveID: "test-prim",
		FromVersion: "1.0.0",
		ToVersion:   "2.0.0",
		Transformations: []FieldTransformation{
			{Type: TransformRename, OldName: "foo", NewName: "bar"},
		},
	}

	data, err := SaveMigrationPlan(plan)
	require.NoError(t, err)

	loaded, err := LoadMigrationPlan(data)
	require.NoError(t, err)
	assert.Equal(t, plan.PrimitiveID, loaded.PrimitiveID)
	assert.Equal(t, plan.FromVersion, loaded.FromVersion)
	assert.Len(t, loaded.Transformations, 1)
}

func TestLoadMigrationPlan_Invalid(t *testing.T) {
	_, err := LoadMigrationPlan([]byte(`{}`))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "missing primitive_id")
}
