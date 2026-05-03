package generate

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testPrimitives() []*primitives.Primitive {
	return []*primitives.Primitive{
		{
			ID:      "metric-card",
			Version: "1.0.0",
			Kind:    primitives.KindUI,
			Intent:  primitives.Intent{Primary: "display", Description: "Shows metrics"},
			Schema: primitives.PrimitiveSchema{
				Config: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"title": map[string]interface{}{"type": "string"},
						"value": map[string]interface{}{"type": "number"},
						"color": map[string]interface{}{
							"type": "string",
							"enum": []interface{}{"red", "green", "blue"},
						},
					},
					"required": []interface{}{"title"},
				},
			},
			Constraints: &primitives.CompositionConstraints{
				AllowedIn: []string{"layout-*"},
			},
		},
		{
			ID:      "layout-grid",
			Version: "1.0.0",
			Kind:    primitives.KindLayout,
			Intent:  primitives.Intent{Primary: "arrange", Description: "Grid layout"},
			Schema: primitives.PrimitiveSchema{
				Config: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"columns": map[string]interface{}{"type": "integer"},
						"gap":     map[string]interface{}{"type": "number"},
					},
				},
			},
			Constraints: &primitives.CompositionConstraints{
				CanContain:  []string{"*"},
				MaxChildren: 50,
			},
		},
	}
}

func TestGenerateReact(t *testing.T) {
	gen := NewGenerator()
	result, err := gen.Generate(GenerateRequest{
		Primitives: testPrimitives(),
		Framework:  FrameworkReact,
	})

	require.NoError(t, err)
	// 2 components + 1 index
	assert.Len(t, result.Files, 3)

	// Check MetricCard component
	var metricCard *GeneratedFile
	for i := range result.Files {
		if result.Files[i].Path == "MetricCard.tsx" {
			metricCard = &result.Files[i]
			break
		}
	}
	require.NotNil(t, metricCard)
	assert.Contains(t, metricCard.Content, "MetricCardProps")
	assert.Contains(t, metricCard.Content, "title")
	assert.Contains(t, metricCard.Content, "value")
	assert.Contains(t, metricCard.Content, "'red' | 'green' | 'blue'") // enum type
	assert.Contains(t, metricCard.Content, "data-primitive=\"metric-card\"")
	assert.Contains(t, metricCard.Content, "allowedIn")

	// Check LayoutGrid component
	var layoutGrid *GeneratedFile
	for i := range result.Files {
		if result.Files[i].Path == "LayoutGrid.tsx" {
			layoutGrid = &result.Files[i]
			break
		}
	}
	require.NotNil(t, layoutGrid)
	assert.Contains(t, layoutGrid.Content, "children?: React.ReactNode")
	assert.Contains(t, layoutGrid.Content, "canContain")
	assert.Contains(t, layoutGrid.Content, "maxChildren: 50")

	// Check index file
	var index *GeneratedFile
	for i := range result.Files {
		if result.Files[i].Path == "index.ts" {
			index = &result.Files[i]
			break
		}
	}
	require.NotNil(t, index)
	assert.Contains(t, index.Content, "MetricCard")
	assert.Contains(t, index.Content, "LayoutGrid")
}

func TestGenerateVue(t *testing.T) {
	gen := NewGenerator()
	result, err := gen.Generate(GenerateRequest{
		Primitives: testPrimitives(),
		Framework:  FrameworkVue,
	})

	require.NoError(t, err)
	assert.Len(t, result.Files, 3)

	var metricCard *GeneratedFile
	for i := range result.Files {
		if result.Files[i].Path == "MetricCard.vue" {
			metricCard = &result.Files[i]
			break
		}
	}
	require.NotNil(t, metricCard)
	assert.Contains(t, metricCard.Content, "<script setup lang=\"ts\">")
	assert.Contains(t, metricCard.Content, "interface Props")
	assert.Contains(t, metricCard.Content, "defineProps<Props>()")
	assert.Contains(t, metricCard.Content, "data-primitive")
}

func TestGenerateSvelte(t *testing.T) {
	gen := NewGenerator()
	result, err := gen.Generate(GenerateRequest{
		Primitives: testPrimitives(),
		Framework:  FrameworkSvelte,
	})

	require.NoError(t, err)
	assert.Len(t, result.Files, 3)

	var metricCard *GeneratedFile
	for i := range result.Files {
		if result.Files[i].Path == "MetricCard.svelte" {
			metricCard = &result.Files[i]
			break
		}
	}
	require.NotNil(t, metricCard)
	assert.Contains(t, metricCard.Content, "<script lang=\"ts\">")
	assert.Contains(t, metricCard.Content, "export let title")
	assert.Contains(t, metricCard.Content, "data-primitive=\"metric-card\"")
}

func TestGenerateUnknownFramework(t *testing.T) {
	gen := NewGenerator()
	_, err := gen.Generate(GenerateRequest{
		Primitives: testPrimitives(),
		Framework:  "angular",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown framework")
}

func TestToPascalCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"metric-card", "MetricCard"},
		{"layout_grid", "LayoutGrid"},
		{"simple", "Simple"},
		{"a-b-c", "ABC"},
	}

	for _, tc := range tests {
		assert.Equal(t, tc.expected, toPascalCase(tc.input))
	}
}

func TestJsonSchemaToTSType(t *testing.T) {
	tests := []struct {
		name     string
		schema   interface{}
		expected string
	}{
		{"string", map[string]interface{}{"type": "string"}, "string"},
		{"number", map[string]interface{}{"type": "number"}, "number"},
		{"boolean", map[string]interface{}{"type": "boolean"}, "boolean"},
		{"integer", map[string]interface{}{"type": "integer"}, "number"},
		{"array", map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}}, "string[]"},
		{"object", map[string]interface{}{"type": "object"}, "Record<string, any>"},
		{"enum", map[string]interface{}{"type": "string", "enum": []interface{}{"a", "b"}}, "'a' | 'b'"},
		{"unknown", "not a map", "any"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, jsonSchemaToTSType(tc.schema))
		})
	}
}
