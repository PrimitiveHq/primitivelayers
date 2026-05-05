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

// --- Additional tests for changeToTransformation ---

func TestChangeToTransformation_AllDescriptionPatterns(t *testing.T) {
	tests := []struct {
		name     string
		change   Change
		expected TransformationType
	}{
		{
			name:     "Removed config property (major) - path doesn't trigger config branch",
			change:   Change{Type: ChangeMajor, Description: "Removed config property color", Path: "schema.config.properties.color"},
			expected: TransformDefaultFill,
		},
		{
			name:     "Added required config property (major) - path doesn't trigger config branch",
			change:   Change{Type: ChangeMajor, Description: "Added required config property name", Path: "schema.config.properties.name"},
			expected: TransformDefaultFill,
		},
		{
			name:     "Made field required (major) - path doesn't trigger config branch",
			change:   Change{Type: ChangeMajor, Description: "Made field title required", Path: "schema.config.properties.title"},
			expected: TransformDefaultFill,
		},
		{
			name:     "Unrecognized major change at config path defaults to default_fill",
			change:   Change{Type: ChangeMajor, Description: "Changed config property type", Path: "schema.config.properties.foo"},
			expected: TransformDefaultFill,
		},
		{
			name:     "Added optional property",
			change:   Change{Type: ChangeMinor, Description: "Added optional config property subtitle", Path: "subtitle"},
			expected: TransformDefaultFill,
		},
		{
			name:     "Added output port",
			change:   Change{Type: ChangeMinor, Description: "Added output port: selected", Path: "output_ports"},
			expected: TransformPortAdd,
		},
		{
			name:     "Added event",
			change:   Change{Type: ChangeMinor, Description: "Added event: onClick", Path: "events"},
			expected: TransformPortAdd,
		},
		{
			name:     "Removed input port",
			change:   Change{Type: ChangeMajor, Description: "Removed input port: data", Path: "input_ports"},
			expected: TransformPortRemove,
		},
		{
			name:     "Removed output port",
			change:   Change{Type: ChangeMajor, Description: "Removed output port: selected", Path: "output_ports"},
			expected: TransformPortRemove,
		},
		{
			name:     "Removed event",
			change:   Change{Type: ChangeMajor, Description: "Removed event: onClick", Path: "events"},
			expected: TransformPortRemove,
		},
		{
			name:     "Added allowed_in constraint",
			change:   Change{Type: ChangeMinor, Description: "Added layout-grid to allowed_in", Path: "constraints"},
			expected: TransformConstraintMod,
		},
		{
			name:     "Removed allowed_in constraint",
			change:   Change{Type: ChangeMajor, Description: "Removed layout-stack from allowed_in", Path: "constraints"},
			expected: TransformConstraintMod,
		},
		{
			name:     "Changed intent",
			change:   Change{Type: ChangeMinor, Description: "Changed intent from display to show", Path: "intent"},
			expected: TransformConstraintMod,
		},
		{
			name:     "Unrecognized description defaults to DefaultFill",
			change:   Change{Type: ChangePatch, Description: "Updated documentation", Path: "docs"},
			expected: TransformDefaultFill,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := changeToTransformation(tt.change)
			assert.Equal(t, tt.expected, result.Type)
			assert.Equal(t, tt.change.Path, result.Path)
			assert.Equal(t, tt.change.Description, result.Description)
		})
	}
}

// --- Additional tests for applyToConfig ---

func TestApplyToConfig_NilConfig(t *testing.T) {
	result := applyToConfig(nil, FieldTransformation{Type: TransformRename, OldName: "a", NewName: "b"})
	assert.False(t, result)
}

func TestApplyToConfig_Rename_ExistingKey(t *testing.T) {
	config := map[string]interface{}{"old_key": "value"}
	applied := applyToConfig(config, FieldTransformation{
		Type:    TransformRename,
		OldName: "old_key",
		NewName: "new_key",
	})
	assert.True(t, applied)
	assert.Equal(t, "value", config["new_key"])
	_, exists := config["old_key"]
	assert.False(t, exists)
}

func TestApplyToConfig_Rename_MissingKey(t *testing.T) {
	config := map[string]interface{}{"other": "value"}
	applied := applyToConfig(config, FieldTransformation{
		Type:    TransformRename,
		OldName: "missing",
		NewName: "new_key",
	})
	assert.False(t, applied)
}

func TestApplyToConfig_Rename_EmptyNames(t *testing.T) {
	config := map[string]interface{}{"key": "value"}
	applied := applyToConfig(config, FieldTransformation{Type: TransformRename})
	assert.False(t, applied)
}

func TestApplyToConfig_Remove(t *testing.T) {
	config := map[string]interface{}{"color": "red", "title": "hello"}
	applied := applyToConfig(config, FieldTransformation{
		Type: TransformRemove,
		Path: "schema.config.properties.color",
	})
	assert.True(t, applied)
	_, exists := config["color"]
	assert.False(t, exists)
	assert.Equal(t, "hello", config["title"])
}

func TestApplyToConfig_Remove_MissingKey(t *testing.T) {
	config := map[string]interface{}{"title": "hello"}
	applied := applyToConfig(config, FieldTransformation{
		Type: TransformRemove,
		Path: "schema.config.properties.nonexistent",
	})
	assert.False(t, applied)
}

func TestApplyToConfig_TypeCoerce(t *testing.T) {
	config := map[string]interface{}{"count": "42"}
	applied := applyToConfig(config, FieldTransformation{
		Type:    TransformTypeCoerce,
		OldType: "string",
		NewType: "int",
	})
	assert.True(t, applied)
}

func TestApplyToConfig_DefaultFill_AbsentKey(t *testing.T) {
	config := map[string]interface{}{"title": "hello"}
	applied := applyToConfig(config, FieldTransformation{
		Type:         TransformDefaultFill,
		Path:         "config.subtitle",
		DefaultValue: "default subtitle",
	})
	assert.True(t, applied)
	assert.Equal(t, "default subtitle", config["subtitle"])
}

func TestApplyToConfig_DefaultFill_ExistingKey(t *testing.T) {
	config := map[string]interface{}{"subtitle": "existing"}
	applied := applyToConfig(config, FieldTransformation{
		Type:         TransformDefaultFill,
		Path:         "config.subtitle",
		DefaultValue: "default",
	})
	assert.False(t, applied)
	assert.Equal(t, "existing", config["subtitle"])
}

func TestApplyToConfig_DefaultFill_NilDefaultValue(t *testing.T) {
	config := map[string]interface{}{}
	applied := applyToConfig(config, FieldTransformation{
		Type: TransformDefaultFill,
		Path: "config.field",
	})
	assert.False(t, applied)
}

func TestApplyToConfig_SchemaOnlyTransformations(t *testing.T) {
	config := map[string]interface{}{}
	for _, tt := range []TransformationType{TransformAdd, TransformPortAdd, TransformPortRemove, TransformConstraintMod} {
		applied := applyToConfig(config, FieldTransformation{Type: tt})
		assert.True(t, applied, "expected %s to return true", tt)
	}
}

// --- Additional tests for Migrate ---

func TestMigrate_DryRunDoesNotModifyOriginal(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "card",
			Config:    map[string]interface{}{"title": "Original"},
		},
	}

	plan := &MigrationPlan{
		PrimitiveID: "card",
		Transformations: []FieldTransformation{
			{Type: TransformDefaultFill, Path: "color", DefaultValue: "blue"},
		},
	}

	result := Migrate(tree, plan, true)
	assert.True(t, result.DryRun)
	assert.True(t, result.Success)
	// Original tree should not have the new key
	_, exists := tree.Root.Config["color"]
	assert.False(t, exists)
	// After tree should have it
	assert.Equal(t, "blue", result.After.Root.Config["color"])
}

func TestMigrate_NoMatchingPrimitives(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Config:    map[string]interface{}{},
		},
	}

	plan := &MigrationPlan{
		PrimitiveID: "nonexistent",
		Transformations: []FieldTransformation{
			{Type: TransformDefaultFill, Path: "field", DefaultValue: "value"},
		},
	}

	result := Migrate(tree, plan, false)
	assert.True(t, result.Success)
	assert.Equal(t, 0, result.Applied)
	assert.Equal(t, 1, result.Skipped)
	assert.Len(t, result.Warnings, 1)
}

func TestMigrate_NestedChildMatching(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Config:    map[string]interface{}{},
			Children: []compose.ChildAssignment{
				{
					Slot:      "default",
					Primitive: "container",
					Config:    map[string]interface{}{},
					Children: []compose.ChildAssignment{
						{
							Slot:      "inner",
							Primitive: "target-prim",
							Config:    map[string]interface{}{"title": "Nested"},
						},
					},
				},
			},
		},
	}

	plan := &MigrationPlan{
		PrimitiveID: "target-prim",
		Transformations: []FieldTransformation{
			{Type: TransformDefaultFill, Path: "subtitle", DefaultValue: "added"},
		},
	}

	result := Migrate(tree, plan, false)
	assert.True(t, result.Success)
	assert.Equal(t, 1, result.Applied)
	assert.Equal(t, "added", result.After.Root.Children[0].Children[0].Config["subtitle"])
}

func TestMigrate_WithMetadataName(t *testing.T) {
	tree := &compose.CompositionTree{
		Metadata: &compose.CompositionMetadata{Name: "my-comp"},
		Root: compose.PrimitiveInstance{
			Primitive: "card",
			Config:    map[string]interface{}{},
		},
	}

	plan := &MigrationPlan{
		PrimitiveID:     "card",
		Transformations: []FieldTransformation{{Type: TransformTypeCoerce}},
	}

	result := Migrate(tree, plan, false)
	assert.Equal(t, "my-comp", result.CompositionID)
}

func TestMigrate_SerializationRoundTrip(t *testing.T) {
	plan := &MigrationPlan{
		PrimitiveID: "widget",
		FromVersion: "1.0.0",
		ToVersion:   "2.0.0",
		Breaking:    true,
		Transformations: []FieldTransformation{
			{Type: TransformRename, OldName: "old", NewName: "new", Path: "config.old"},
			{Type: TransformRemove, Path: "config.deprecated"},
			{Type: TransformDefaultFill, Path: "config.added", DefaultValue: 42},
		},
	}

	data, err := SaveMigrationPlan(plan)
	require.NoError(t, err)

	loaded, err := LoadMigrationPlan(data)
	require.NoError(t, err)
	assert.Equal(t, plan.PrimitiveID, loaded.PrimitiveID)
	assert.Equal(t, plan.Breaking, loaded.Breaking)
	assert.Len(t, loaded.Transformations, 3)
	assert.Equal(t, TransformRename, loaded.Transformations[0].Type)
	assert.Equal(t, TransformRemove, loaded.Transformations[1].Type)
	assert.Equal(t, TransformDefaultFill, loaded.Transformations[2].Type)
}

func TestApplyToChild_MismatchedPrimitiveID(t *testing.T) {
	child := &compose.ChildAssignment{
		Primitive: "other-prim",
		Config:    map[string]interface{}{"key": "val"},
	}

	applied := applyToChild(child, FieldTransformation{
		Type:         TransformDefaultFill,
		Path:         "field",
		DefaultValue: "new",
	}, "target-prim")
	assert.False(t, applied)
}

func TestApplyToChild_MatchingPrimitiveID(t *testing.T) {
	child := &compose.ChildAssignment{
		Primitive: "target-prim",
		Config:    map[string]interface{}{},
	}

	applied := applyToChild(child, FieldTransformation{
		Type:         TransformDefaultFill,
		Path:         "color",
		DefaultValue: "red",
	}, "target-prim")
	assert.True(t, applied)
	assert.Equal(t, "red", child.Config["color"])
}

func TestApplyToChild_RecursiveMatch(t *testing.T) {
	child := &compose.ChildAssignment{
		Primitive: "wrapper",
		Config:    map[string]interface{}{},
		Children: []compose.ChildAssignment{
			{
				Primitive: "target-prim",
				Config:    map[string]interface{}{},
			},
		},
	}

	applied := applyToChild(child, FieldTransformation{
		Type:         TransformDefaultFill,
		Path:         "field",
		DefaultValue: "value",
	}, "target-prim")
	assert.True(t, applied)
}
