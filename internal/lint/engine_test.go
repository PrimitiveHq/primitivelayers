package lint

import (
	"os"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRegistry() *primitives.Registry {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "grid",
		Version: "1.0.0",
		Kind:    primitives.KindLayout,
		Intent:  primitives.Intent{Primary: "layout"},
		Schema: primitives.PrimitiveSchema{
			Slots: []primitives.SlotDeclaration{
				{Name: "content"},
				{Name: "sidebar"},
			},
		},
		Constraints: &primitives.CompositionConstraints{MaxInstances: 5},
	})
	reg.Register(&primitives.Primitive{
		ID:      "card",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "display"},
		Schema: primitives.PrimitiveSchema{
			InputPorts:  []primitives.Port{{Name: "data"}},
			OutputPorts: []primitives.Port{{Name: "click", DataType: "event"}},
		},
	})
	reg.Register(&primitives.Primitive{
		ID:       "old-widget",
		Version:  "1.0.0",
		Kind:     primitives.KindUI,
		Intent:   primitives.Intent{Primary: "display"},
		Metadata: &primitives.PrimitiveMetadata{Deprecated: true},
	})
	return reg
}

func TestNewEngine(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)
	assert.NotNil(t, engine)

	rules := engine.ListRules()
	assert.True(t, len(rules) >= 15, "Expected at least 15 built-in rules, got %d", len(rules))
}

func TestUnusedDataPipe(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
		},
		DataPipes: []compose.DataPipe{
			{
				From: compose.PipeEndpoint{InstanceID: "nonexistent", Port: "out"},
				To:   compose.PipeEndpoint{InstanceID: "grid-1", Port: "in"},
			},
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "unused-data-pipe" {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected unused-data-pipe diagnostic")
}

func TestEmptyComposition(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "grid",
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "empty-composition" {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected empty-composition diagnostic")
}

func TestDeprecatedPrimitive(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "old-widget",
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "deprecated-primitive" {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected deprecated-primitive diagnostic")
}

func TestCircularDataPipe(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
		},
		DataPipes: []compose.DataPipe{
			{
				From: compose.PipeEndpoint{InstanceID: "grid-1", Port: "out"},
				To:   compose.PipeEndpoint{InstanceID: "grid-1", Port: "in"},
			},
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "circular-data-pipe" {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected circular-data-pipe diagnostic")
}

func TestDuplicateInstanceID(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "dup-id",
			Children: []compose.ChildAssignment{
				{Slot: "content", Primitive: "card", InstanceID: "dup-id"},
			},
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "duplicate-instance-id" {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected duplicate-instance-id diagnostic")
}

func TestDisableRule(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)
	engine.SetConfig(&LintConfig{
		Rules: map[string]RuleConfig{
			"empty-composition": {Enabled: false},
		},
	})

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "grid"},
	}

	result := engine.Run(tree)
	for _, d := range result.Diagnostics {
		assert.NotEqual(t, "empty-composition", d.RuleID)
	}
}

func TestFormatSARIF(t *testing.T) {
	result := &LintResult{
		Diagnostics: []LintDiagnostic{
			{RuleID: "test-rule", Severity: SeverityError, Message: "test error"},
		},
	}

	data, err := FormatSARIF(result)
	require.NoError(t, err)
	assert.Contains(t, string(data), "sarif")
	assert.Contains(t, string(data), "test-rule")
}

func TestMissingDescription(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "grid",
			Children:  []compose.ChildAssignment{{Slot: "content", Primitive: "card"}},
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "missing-description" {
			found = true
			break
		}
	}
	assert.True(t, found)
}

func TestLoadConfig_ValidJSON(t *testing.T) {
	tmpFile := t.TempDir() + "/lint.json"
	data := `{
		"rules": {
			"empty-composition": {"enabled": false, "severity": "info"},
			"deprecated-primitive": {"enabled": true, "severity": "error"}
		}
	}`
	os.WriteFile(tmpFile, []byte(data), 0644)

	config, err := LoadConfig(tmpFile)
	require.NoError(t, err)
	assert.Len(t, config.Rules, 2)
	assert.False(t, config.Rules["empty-composition"].Enabled)
	assert.Equal(t, Severity("error"), config.Rules["deprecated-primitive"].Severity)
}

func TestLoadConfig_MissingFile(t *testing.T) {
	_, err := LoadConfig("/nonexistent/lint.json")
	assert.Error(t, err)
}

func TestLoadConfig_MalformedJSON(t *testing.T) {
	tmpFile := t.TempDir() + "/bad.json"
	os.WriteFile(tmpFile, []byte("{bad json}"), 0644)

	_, err := LoadConfig(tmpFile)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid lint config")
}

func TestLoadConfig_EmptyJSON(t *testing.T) {
	tmpFile := t.TempDir() + "/empty.json"
	os.WriteFile(tmpFile, []byte("{}"), 0644)

	config, err := LoadConfig(tmpFile)
	require.NoError(t, err)
	assert.Nil(t, config.Rules)
}

func TestExcessiveNesting(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	// Build a tree with depth 10 (> maxDepth of 8)
	children := []compose.ChildAssignment{
		{Slot: "content", Primitive: "card"},
	}
	for i := 0; i < 9; i++ {
		children = []compose.ChildAssignment{
			{Slot: "content", Primitive: "card", Children: children},
		}
	}

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "grid",
			Children:  children,
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "excessive-nesting" {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected excessive-nesting diagnostic")
}

func TestUnreachableNodes(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive:  "grid",
			InstanceID: "grid-1",
		},
		DataPipes: []compose.DataPipe{
			{
				From: compose.PipeEndpoint{InstanceID: "phantom", Port: "out"},
				To:   compose.PipeEndpoint{InstanceID: "grid-1", Port: "in"},
			},
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "unreachable-primitive" {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected unreachable-primitive diagnostic")
}

func TestMissingDataType(t *testing.T) {
	reg := setupRegistry()
	engine := NewEngine(reg)

	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "card",
			Children:  []compose.ChildAssignment{{Slot: "content", Primitive: "grid"}},
		},
	}

	result := engine.Run(tree)
	found := false
	for _, d := range result.Diagnostics {
		if d.RuleID == "missing-data-type" {
			found = true
			break
		}
	}
	assert.True(t, found, "Expected missing-data-type diagnostic for card's input port without data_type")
}
