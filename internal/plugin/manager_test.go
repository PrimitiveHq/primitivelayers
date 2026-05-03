package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockPlugin is a test plugin implementation.
type mockPlugin struct {
	manifest    *PluginManifest
	initialized bool
	shutdown    bool
}

func (m *mockPlugin) Manifest() *PluginManifest { return m.manifest }
func (m *mockPlugin) Init(config map[string]interface{}) error {
	m.initialized = true
	return nil
}
func (m *mockPlugin) Shutdown() error {
	m.shutdown = true
	return nil
}

// mockValidatorPlugin implements ValidatorPlugin.
type mockValidatorPlugin struct {
	mockPlugin
}

func (m *mockValidatorPlugin) Validate(tree *compose.CompositionTree, reg *primitives.Registry) ([]ValidationResult, error) {
	return []ValidationResult{
		{Code: "TEST_RULE", Message: "test validation", Severity: "warning"},
	}, nil
}

func TestNewManager(t *testing.T) {
	mgr := NewManager("./plugins")
	assert.NotNil(t, mgr)
	assert.Empty(t, mgr.List())
}

func TestRegisterAndGet(t *testing.T) {
	mgr := NewManager("./plugins")
	p := &mockPlugin{
		manifest: &PluginManifest{
			ID:           "test-plugin",
			Name:         "Test Plugin",
			Version:      "1.0.0",
			Capabilities: []Capability{CapValidator},
		},
	}

	err := mgr.Register(p)
	require.NoError(t, err)

	got, ok := mgr.Get("test-plugin")
	assert.True(t, ok)
	assert.Equal(t, "test-plugin", got.Manifest().ID)

	list := mgr.List()
	assert.Len(t, list, 1)
	assert.Equal(t, StateLoaded, list[0].State)
}

func TestRegister_Duplicate(t *testing.T) {
	mgr := NewManager("./plugins")
	p := &mockPlugin{manifest: &PluginManifest{ID: "dup", Name: "Dup"}}

	mgr.Register(p)
	err := mgr.Register(p)
	assert.Error(t, err)
}

func TestRegister_InvalidManifest(t *testing.T) {
	mgr := NewManager("./plugins")
	err := mgr.Register(&mockPlugin{manifest: &PluginManifest{}})
	assert.Error(t, err)
}

func TestInitAndShutdown(t *testing.T) {
	mgr := NewManager("./plugins")
	p := &mockPlugin{manifest: &PluginManifest{ID: "init-test", Name: "Test"}}
	mgr.Register(p)

	err := mgr.Init("init-test", nil)
	require.NoError(t, err)
	assert.True(t, p.initialized)

	info := mgr.List()[0]
	assert.Equal(t, StateInitialized, info.State)

	err = mgr.Shutdown("init-test")
	require.NoError(t, err)
	assert.True(t, p.shutdown)
}

func TestRemove(t *testing.T) {
	mgr := NewManager("./plugins")
	p := &mockPlugin{manifest: &PluginManifest{ID: "remove-test", Name: "Test"}}
	mgr.Register(p)

	err := mgr.Remove("remove-test")
	require.NoError(t, err)
	assert.Empty(t, mgr.List())
}

func TestGetValidators(t *testing.T) {
	mgr := NewManager("./plugins")

	vp := &mockValidatorPlugin{
		mockPlugin: mockPlugin{
			manifest: &PluginManifest{
				ID:           "validator-plugin",
				Name:         "Validator",
				Capabilities: []Capability{CapValidator},
			},
		},
	}
	mgr.Register(vp)

	validators := mgr.GetValidators()
	assert.Len(t, validators, 1)
}

func TestShutdownAll(t *testing.T) {
	mgr := NewManager("./plugins")
	p1 := &mockPlugin{manifest: &PluginManifest{ID: "p1", Name: "P1"}}
	p2 := &mockPlugin{manifest: &PluginManifest{ID: "p2", Name: "P2"}}

	mgr.Register(p1)
	mgr.Register(p2)
	mgr.Init("p1", nil)
	mgr.Init("p2", nil)

	mgr.ShutdownAll()
	assert.True(t, p1.shutdown)
	assert.True(t, p2.shutdown)
}

func TestScaffoldPlugin(t *testing.T) {
	dir := t.TempDir()
	manifest := &PluginManifest{
		ID:           "my-plugin",
		Name:         "My Plugin",
		Version:      "1.0.0",
		Description:  "A test plugin",
		Capabilities: []Capability{CapValidator},
	}

	err := ScaffoldPlugin(dir, manifest)
	require.NoError(t, err)

	// Check files were created
	assert.FileExists(t, filepath.Join(dir, "my-plugin", "plugin.json"))
	assert.FileExists(t, filepath.Join(dir, "my-plugin", "main.go"))
	assert.FileExists(t, filepath.Join(dir, "my-plugin", "README.md"))

	// Verify manifest can be loaded back
	loaded, err := LoadManifest(filepath.Join(dir, "my-plugin", "plugin.json"))
	require.NoError(t, err)
	assert.Equal(t, "my-plugin", loaded.ID)
}

func TestDiscoverPlugins(t *testing.T) {
	dir := t.TempDir()

	// Create two plugin dirs with manifests
	for _, id := range []string{"plugin-a", "plugin-b"} {
		pluginDir := filepath.Join(dir, id)
		os.MkdirAll(pluginDir, 0755)
		data, _ := json.MarshalIndent(&PluginManifest{ID: id, Name: id}, "", "  ")
		os.WriteFile(filepath.Join(pluginDir, "plugin.json"), data, 0644)
	}

	manifests, err := DiscoverPlugins(dir)
	require.NoError(t, err)
	assert.Len(t, manifests, 2)
}

func TestLoadManifest_Invalid(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "bad.json"), []byte(`{}`), 0644)

	_, err := LoadManifest(filepath.Join(dir, "bad.json"))
	assert.Error(t, err)
}
