// Package plugin implements a plugin extension system with lifecycle hooks
// and manifest-based capability declarations. Plugins can provide custom
// validators, constraint types, render targets, and storage backends.
package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// Capability declares what a plugin provides.
type Capability string

const (
	CapValidator      Capability = "validator"
	CapConstraintType Capability = "constraint_type"
	CapRenderTarget   Capability = "render_target"
	CapStorageBackend Capability = "storage_backend"
	CapLintRule       Capability = "lint_rule"
	CapImporter       Capability = "importer"
)

// PluginState represents the lifecycle state of a plugin.
type PluginState string

const (
	StateUnloaded    PluginState = "unloaded"
	StateLoaded      PluginState = "loaded"
	StateInitialized PluginState = "initialized"
	StateRunning     PluginState = "running"
	StateStopped     PluginState = "stopped"
	StateError       PluginState = "error"
)

// PluginManifest describes a plugin's metadata and capabilities.
type PluginManifest struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Version      string       `json:"version"`
	Description  string       `json:"description,omitempty"`
	Author       string       `json:"author,omitempty"`
	Capabilities []Capability `json:"capabilities"`
	EntryPoint   string       `json:"entry_point"`
	MinPLVersion string       `json:"min_pl_version,omitempty"`
	Config       interface{}  `json:"config,omitempty"`
}

// Plugin is the interface that all plugins must implement.
type Plugin interface {
	// Manifest returns the plugin's manifest.
	Manifest() *PluginManifest
	// Init initializes the plugin with configuration.
	Init(config map[string]interface{}) error
	// Shutdown gracefully stops the plugin.
	Shutdown() error
}

// ValidatorPlugin extends Plugin with validation capabilities.
type ValidatorPlugin interface {
	Plugin
	// Validate runs custom validation on a composition.
	Validate(tree *compose.CompositionTree, registry *primitives.Registry) ([]ValidationResult, error)
}

// ValidationResult is the outcome of a plugin validation.
type ValidationResult struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Path     string `json:"path,omitempty"`
	Severity string `json:"severity"` // "error", "warning", "info"
}

// RenderTargetPlugin extends Plugin with render capabilities.
type RenderTargetPlugin interface {
	Plugin
	// RenderTargetName returns the name of the render target.
	RenderTargetName() string
	// Render produces output from a composition.
	Render(tree *compose.CompositionTree, registry *primitives.Registry) (interface{}, error)
}

// PluginInfo tracks a loaded plugin's runtime state.
type PluginInfo struct {
	Manifest    *PluginManifest `json:"manifest"`
	State       PluginState     `json:"state"`
	LoadedAt    time.Time       `json:"loaded_at"`
	Source      string          `json:"source"` // file path or URL
	LastError   string          `json:"last_error,omitempty"`
	plugin      Plugin
}

// Manager handles plugin lifecycle: loading, initialization, and shutdown.
type Manager struct {
	mu        sync.RWMutex
	plugins   map[string]*PluginInfo
	pluginDir string
}

// NewManager creates a new plugin manager.
func NewManager(pluginDir string) *Manager {
	return &Manager{
		plugins:   make(map[string]*PluginInfo),
		pluginDir: pluginDir,
	}
}

// Register adds a plugin to the manager (for built-in or programmatic plugins).
func (m *Manager) Register(p Plugin) error {
	manifest := p.Manifest()
	if manifest == nil || manifest.ID == "" {
		return fmt.Errorf("plugin must have a valid manifest with ID")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.plugins[manifest.ID]; exists {
		return fmt.Errorf("plugin already registered: %s", manifest.ID)
	}

	m.plugins[manifest.ID] = &PluginInfo{
		Manifest: manifest,
		State:    StateLoaded,
		LoadedAt: time.Now().UTC(),
		Source:   "builtin",
		plugin:   p,
	}

	return nil
}

// Init initializes a plugin with configuration.
func (m *Manager) Init(pluginID string, config map[string]interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	info, ok := m.plugins[pluginID]
	if !ok {
		return fmt.Errorf("plugin not found: %s", pluginID)
	}

	if info.State != StateLoaded {
		return fmt.Errorf("plugin %s is in state %s, expected loaded", pluginID, info.State)
	}

	if err := info.plugin.Init(config); err != nil {
		info.State = StateError
		info.LastError = err.Error()
		return fmt.Errorf("plugin init failed: %w", err)
	}

	info.State = StateInitialized
	return nil
}

// Shutdown gracefully stops a plugin.
func (m *Manager) Shutdown(pluginID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	info, ok := m.plugins[pluginID]
	if !ok {
		return fmt.Errorf("plugin not found: %s", pluginID)
	}

	if err := info.plugin.Shutdown(); err != nil {
		info.State = StateError
		info.LastError = err.Error()
		return err
	}

	info.State = StateStopped
	return nil
}

// ShutdownAll stops all running plugins.
func (m *Manager) ShutdownAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, info := range m.plugins {
		if info.State == StateInitialized || info.State == StateRunning {
			info.plugin.Shutdown()
			info.State = StateStopped
		}
	}
}

// Remove removes a plugin from the manager.
func (m *Manager) Remove(pluginID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	info, ok := m.plugins[pluginID]
	if !ok {
		return fmt.Errorf("plugin not found: %s", pluginID)
	}

	if info.State == StateInitialized || info.State == StateRunning {
		info.plugin.Shutdown()
	}

	delete(m.plugins, pluginID)
	return nil
}

// Get returns a plugin by ID.
func (m *Manager) Get(pluginID string) (Plugin, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	info, ok := m.plugins[pluginID]
	if !ok {
		return nil, false
	}
	return info.plugin, true
}

// List returns information about all loaded plugins.
func (m *Manager) List() []*PluginInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*PluginInfo, 0, len(m.plugins))
	for _, info := range m.plugins {
		result = append(result, info)
	}
	return result
}

// GetValidators returns all registered validator plugins.
func (m *Manager) GetValidators() []ValidatorPlugin {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var validators []ValidatorPlugin
	for _, info := range m.plugins {
		if vp, ok := info.plugin.(ValidatorPlugin); ok {
			validators = append(validators, vp)
		}
	}
	return validators
}

// GetRenderTargets returns all registered render target plugins.
func (m *Manager) GetRenderTargets() []RenderTargetPlugin {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var targets []RenderTargetPlugin
	for _, info := range m.plugins {
		if rt, ok := info.plugin.(RenderTargetPlugin); ok {
			targets = append(targets, rt)
		}
	}
	return targets
}

// LoadManifest reads a plugin manifest from a JSON file.
func LoadManifest(path string) (*PluginManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}

	var manifest PluginManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("invalid manifest: %w", err)
	}

	if manifest.ID == "" {
		return nil, fmt.Errorf("manifest missing ID")
	}
	if manifest.Name == "" {
		return nil, fmt.Errorf("manifest missing name")
	}

	return &manifest, nil
}

// DiscoverPlugins scans a directory for plugin manifests.
func DiscoverPlugins(dir string) ([]*PluginManifest, error) {
	var manifests []*PluginManifest

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read plugin directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		manifestPath := filepath.Join(dir, entry.Name(), "plugin.json")
		manifest, err := LoadManifest(manifestPath)
		if err != nil {
			continue
		}

		manifests = append(manifests, manifest)
	}

	return manifests, nil
}

// ScaffoldPlugin generates the directory structure for a new plugin.
func ScaffoldPlugin(dir string, manifest *PluginManifest) error {
	pluginDir := filepath.Join(dir, manifest.ID)
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		return fmt.Errorf("failed to create plugin directory: %w", err)
	}

	// Write manifest
	manifestData, _ := json.MarshalIndent(manifest, "", "  ")
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.json"), manifestData, 0644); err != nil {
		return fmt.Errorf("failed to write manifest: %w", err)
	}

	// Write main.go template
	mainGo := fmt.Sprintf(`package main

import (
	"fmt"
)

// %s plugin for PrimitiveLayers
func main() {
	fmt.Println("%s plugin v%s")
}
`, manifest.Name, manifest.Name, manifest.Version)

	if err := os.WriteFile(filepath.Join(pluginDir, "main.go"), []byte(mainGo), 0644); err != nil {
		return fmt.Errorf("failed to write main.go: %w", err)
	}

	// Write README
	readme := fmt.Sprintf("# %s\n\n%s\n\n## Installation\n\n```\npl plugin install %s\n```\n",
		manifest.Name, manifest.Description, manifest.ID)
	if err := os.WriteFile(filepath.Join(pluginDir, "README.md"), []byte(readme), 0644); err != nil {
		return fmt.Errorf("failed to write README: %w", err)
	}

	return nil
}
