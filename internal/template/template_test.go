package template

import (
	"os"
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

// --- Additional tests for LoadFromFile ---

func TestLoadFromFile_FileNotFound(t *testing.T) {
	_, err := LoadFromFile("/nonexistent/path/template.json")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read")
}

func TestLoadFromFile_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/bad.pltemplate.json"
	require.NoError(t, os.WriteFile(path, []byte(`not json at all`), 0644))

	_, err := LoadFromFile(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse")
}

func TestLoadFromFile_EmptyName(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/empty.pltemplate.json"
	require.NoError(t, os.WriteFile(path, []byte(`{"version": "1.0.0"}`), 0644))

	_, err := LoadFromFile(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must have a name")
}

func TestLoadFromFile_ValidRoundTrip(t *testing.T) {
	dir := t.TempDir()
	tmpl := &Template{
		Name:        "roundtrip",
		Version:     "2.0.0",
		Description: "Round trip test",
		Author:      "test-author",
		Tags:        []string{"tag1", "tag2"},
		Parameters: []Parameter{
			{Name: "param1", Type: "string", Default: "default", Required: false},
			{Name: "param2", Type: "number", Required: true},
		},
		Composition: []byte(`{"root": {"primitive": "widget", "config": {"val": "{{param1}}"}}}`),
	}

	path, err := SaveToFile(tmpl, dir)
	require.NoError(t, err)

	loaded, err := LoadFromFile(path)
	require.NoError(t, err)
	assert.Equal(t, "roundtrip", loaded.Name)
	assert.Equal(t, "2.0.0", loaded.Version)
	assert.Equal(t, "test-author", loaded.Author)
	assert.Len(t, loaded.Tags, 2)
	assert.Len(t, loaded.Parameters, 2)
}

// --- Additional tests for SaveToFile ---

func TestSaveToFile_VerifyFilename(t *testing.T) {
	dir := t.TempDir()
	tmpl := &Template{
		Name:        "my-template",
		Version:     "1.0.0",
		Composition: []byte(`{}`),
	}

	path, err := SaveToFile(tmpl, dir)
	require.NoError(t, err)
	assert.Contains(t, path, "my-template.pltemplate.json")
	assert.FileExists(t, path)
}

func TestSaveToFile_VerifyContent(t *testing.T) {
	dir := t.TempDir()
	tmpl := &Template{
		Name:        "content-check",
		Version:     "1.0.0",
		Description: "Check content",
		Composition: []byte(`{"root": {"primitive": "test"}}`),
	}

	path, err := SaveToFile(tmpl, dir)
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "content-check")
	assert.Contains(t, string(data), "1.0.0")
	assert.Contains(t, string(data), "Check content")
}

func TestSaveToFile_NonExistentDir(t *testing.T) {
	dir := t.TempDir()
	nestedDir := dir + "/deep/nested/dir"

	tmpl := &Template{
		Name:        "nested-test",
		Version:     "1.0.0",
		Composition: []byte(`{}`),
	}

	path, err := SaveToFile(tmpl, nestedDir)
	require.NoError(t, err)
	assert.FileExists(t, path)
}
