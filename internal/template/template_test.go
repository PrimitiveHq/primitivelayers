package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetBuiltinTemplate(t *testing.T) {
	tmpl, err := GetBuiltin("dashboard")
	require.NoError(t, err)
	assert.Equal(t, "dashboard", tmpl.Name)
	assert.NotEmpty(t, tmpl.Composition)
}

func TestGetBuiltinNotFound(t *testing.T) {
	_, err := GetBuiltin("nonexistent")
	assert.Error(t, err)
}

func TestListBuiltins(t *testing.T) {
	templates := ListBuiltins()
	assert.Len(t, templates, 5)

	names := make(map[string]bool)
	for _, tmpl := range templates {
		names[tmpl.Name] = true
	}
	assert.True(t, names["dashboard"])
	assert.True(t, names["form"])
	assert.True(t, names["wizard"])
	assert.True(t, names["settings-page"])
	assert.True(t, names["data-table-view"])
}

func TestResolveTemplateDefaults(t *testing.T) {
	tmpl, _ := GetBuiltin("dashboard")
	result, err := tmpl.Resolve(map[string]interface{}{})
	require.NoError(t, err)
	assert.Contains(t, string(result), "My Dashboard")
	assert.Contains(t, string(result), "3")
}

func TestResolveTemplateCustomParams(t *testing.T) {
	tmpl, _ := GetBuiltin("dashboard")
	result, err := tmpl.Resolve(map[string]interface{}{
		"title":   "Sales Dashboard",
		"columns": 4,
	})
	require.NoError(t, err)
	assert.Contains(t, string(result), "Sales Dashboard")
	assert.Contains(t, string(result), "4")
}

func TestResolveRequiredParamMissing(t *testing.T) {
	tmpl := &Template{
		Name: "test",
		Parameters: []Parameter{
			{Name: "required_field", Type: "string", Required: true},
		},
		Composition: []byte(`{"test": "{{required_field}}"}`),
	}
	_, err := tmpl.Resolve(map[string]interface{}{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "required_field")
}

func TestSaveAndLoadTemplate(t *testing.T) {
	dir := t.TempDir()
	tmpl := &Template{
		Name:        "test-template",
		Version:     "1.0.0",
		Description: "A test template",
		Parameters:  []Parameter{{Name: "p1", Type: "string", Default: "hello"}},
		Composition: []byte(`{"root": {"primitive": "test"}}`),
	}

	path, err := SaveToFile(tmpl, dir)
	require.NoError(t, err)

	loaded, err := LoadFromFile(path)
	require.NoError(t, err)
	assert.Equal(t, "test-template", loaded.Name)
	assert.Equal(t, "1.0.0", loaded.Version)
}
