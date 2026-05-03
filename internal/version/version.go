// Package version implements semver breaking-change detection by comparing two
// versions of a primitive and recommending an appropriate version bump.
package version

import (
	"fmt"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// ChangeType represents the severity of a change
type ChangeType string

const (
	ChangeMajor ChangeType = "major"
	ChangeMinor ChangeType = "minor"
	ChangePatch ChangeType = "patch"
)

// Change represents a detected change between versions
type Change struct {
	Type        ChangeType `json:"type"`
	Description string     `json:"description"`
	Primitive   string     `json:"primitive"`
	Path        string     `json:"path,omitempty"`
}

// DetectChanges compares two primitive versions and returns detected changes
func DetectChanges(old, new *primitives.Primitive) []Change {
	var changes []Change

	// Check config schema changes
	if old.Schema.Config != nil && new.Schema.Config != nil {
		configChanges := compareConfigSchemas(old.Schema.Config, new.Schema.Config, old.ID)
		changes = append(changes, configChanges...)
	}

	// Check removed input ports (breaking)
	for _, oldPort := range old.Schema.InputPorts {
		found := false
		for _, newPort := range new.Schema.InputPorts {
			if oldPort.Name == newPort.Name {
				found = true
				break
			}
		}
		if !found {
			changes = append(changes, Change{
				Type:        ChangeMajor,
				Description: fmt.Sprintf("Removed input port %q", oldPort.Name),
				Primitive:   old.ID,
				Path:        "schema.input_ports",
			})
		}
	}

	// Check new output ports (minor)
	for _, newPort := range new.Schema.OutputPorts {
		found := false
		for _, oldPort := range old.Schema.OutputPorts {
			if newPort.Name == oldPort.Name {
				found = true
				break
			}
		}
		if !found {
			changes = append(changes, Change{
				Type:        ChangeMinor,
				Description: fmt.Sprintf("Added output port %q", newPort.Name),
				Primitive:   new.ID,
				Path:        "schema.output_ports",
			})
		}
	}

	// Check removed output ports (breaking)
	for _, oldPort := range old.Schema.OutputPorts {
		found := false
		for _, newPort := range new.Schema.OutputPorts {
			if oldPort.Name == newPort.Name {
				found = true
				break
			}
		}
		if !found {
			changes = append(changes, Change{
				Type:        ChangeMajor,
				Description: fmt.Sprintf("Removed output port %q", oldPort.Name),
				Primitive:   old.ID,
				Path:        "schema.output_ports",
			})
		}
	}

	// Check new events (minor)
	for _, newEvt := range new.Schema.Events {
		found := false
		for _, oldEvt := range old.Schema.Events {
			if newEvt.Name == oldEvt.Name {
				found = true
				break
			}
		}
		if !found {
			changes = append(changes, Change{
				Type:        ChangeMinor,
				Description: fmt.Sprintf("Added event %q", newEvt.Name),
				Primitive:   new.ID,
				Path:        "schema.events",
			})
		}
	}

	// Check removed events (breaking)
	for _, oldEvt := range old.Schema.Events {
		found := false
		for _, newEvt := range new.Schema.Events {
			if oldEvt.Name == newEvt.Name {
				found = true
				break
			}
		}
		if !found {
			changes = append(changes, Change{
				Type:        ChangeMajor,
				Description: fmt.Sprintf("Removed event %q", oldEvt.Name),
				Primitive:   old.ID,
				Path:        "schema.events",
			})
		}
	}

	// Check constraint changes
	if old.Constraints != nil && new.Constraints != nil {
		// Check if allowed_in was narrowed (breaking)
		for _, oldPattern := range old.Constraints.AllowedIn {
			found := false
			for _, newPattern := range new.Constraints.AllowedIn {
				if oldPattern == newPattern {
					found = true
					break
				}
			}
			if !found {
				changes = append(changes, Change{
					Type:        ChangeMajor,
					Description: fmt.Sprintf("Removed %q from allowed_in", oldPattern),
					Primitive:   old.ID,
					Path:        "constraints.allowed_in",
				})
			}
		}

		// Check if allowed_in was expanded (minor)
		for _, newPattern := range new.Constraints.AllowedIn {
			found := false
			for _, oldPattern := range old.Constraints.AllowedIn {
				if newPattern == oldPattern {
					found = true
					break
				}
			}
			if !found {
				changes = append(changes, Change{
					Type:        ChangeMinor,
					Description: fmt.Sprintf("Added %q to allowed_in", newPattern),
					Primitive:   new.ID,
					Path:        "constraints.allowed_in",
				})
			}
		}
	}

	// If intent primary changed, that's a major change
	if old.Intent.Primary != new.Intent.Primary {
		changes = append(changes, Change{
			Type:        ChangeMajor,
			Description: fmt.Sprintf("Changed intent from %q to %q", old.Intent.Primary, new.Intent.Primary),
			Primitive:   old.ID,
			Path:        "intent.primary",
		})
	}

	// If only description/metadata changed, patch
	if len(changes) == 0 {
		if old.Intent.Description != new.Intent.Description {
			changes = append(changes, Change{
				Type:        ChangePatch,
				Description: "Updated intent description",
				Primitive:   old.ID,
				Path:        "intent.description",
			})
		}
	}

	return changes
}

// RecommendedBump returns the recommended semver bump based on detected changes
func RecommendedBump(changes []Change) ChangeType {
	bump := ChangePatch
	for _, c := range changes {
		if c.Type == ChangeMajor {
			return ChangeMajor
		}
		if c.Type == ChangeMinor {
			bump = ChangeMinor
		}
	}
	return bump
}

// compareConfigSchemas detects breaking and non-breaking changes between two
// JSON Schema config objects. It expects schemas following the JSON Schema
// "object" structure with optional "properties" (map of property definitions)
// and "required" (list of required property names). Changes are classified as:
//   - Major (breaking): removed properties, newly required properties
//   - Minor (additive): new optional properties
//   - Major (breaking): existing optional property made required
func compareConfigSchemas(oldConfig, newConfig map[string]interface{}, primID string) []Change {
	var changes []Change

	oldProps := getMapValue(oldConfig, "properties")
	newProps := getMapValue(newConfig, "properties")

	oldRequired := getStringSlice(oldConfig, "required")
	newRequired := getStringSlice(newConfig, "required")

	// Check for removed properties (breaking)
	for key := range oldProps {
		if _, exists := newProps[key]; !exists {
			changes = append(changes, Change{
				Type:        ChangeMajor,
				Description: fmt.Sprintf("Removed config property %q", key),
				Primitive:   primID,
				Path:        fmt.Sprintf("schema.config.properties.%s", key),
			})
		}
	}

	// Check for new properties
	for key := range newProps {
		if _, exists := oldProps[key]; !exists {
			// New optional property = minor, new required = major
			isRequired := contains(newRequired, key)
			if isRequired {
				changes = append(changes, Change{
					Type:        ChangeMajor,
					Description: fmt.Sprintf("Added required config property %q", key),
					Primitive:   primID,
					Path:        fmt.Sprintf("schema.config.properties.%s", key),
				})
			} else {
				changes = append(changes, Change{
					Type:        ChangeMinor,
					Description: fmt.Sprintf("Added optional config property %q", key),
					Primitive:   primID,
					Path:        fmt.Sprintf("schema.config.properties.%s", key),
				})
			}
		}
	}

	// Check for newly required properties (breaking)
	for _, req := range newRequired {
		if !contains(oldRequired, req) && oldProps[req] != nil {
			changes = append(changes, Change{
				Type:        ChangeMajor,
				Description: fmt.Sprintf("Made config property %q required", req),
				Primitive:   primID,
				Path:        fmt.Sprintf("schema.config.properties.%s", req),
			})
		}
	}

	return changes
}

func getMapValue(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key]; ok {
		if vm, ok := v.(map[string]interface{}); ok {
			return vm
		}
	}
	return map[string]interface{}{}
}

func getStringSlice(m map[string]interface{}, key string) []string {
	if v, ok := m[key]; ok {
		switch s := v.(type) {
		case []string:
			return s
		case []interface{}:
			result := make([]string, 0, len(s))
			for _, item := range s {
				if str, ok := item.(string); ok {
					result = append(result, str)
				}
			}
			return result
		}
	}
	return nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
