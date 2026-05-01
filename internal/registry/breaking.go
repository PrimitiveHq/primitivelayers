package registry

import (
	"fmt"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

// BreakingChangeType categorises a detected breaking change.
type BreakingChangeType string

const (
	BreakingRemoved         BreakingChangeType = "PROPERTY_REMOVED"
	BreakingTypeChanged     BreakingChangeType = "TYPE_CHANGED"
	BreakingRequiredAdded   BreakingChangeType = "REQUIRED_ADDED"
	BreakingConstraintAdded BreakingChangeType = "CONSTRAINT_ADDED"
)

// BreakingChange describes a single incompatible change between versions.
type BreakingChange struct {
	Type     BreakingChangeType `json:"type"`
	Path     string             `json:"path"`
	Message  string             `json:"message"`
	OldValue string             `json:"old_value,omitempty"`
	NewValue string             `json:"new_value,omitempty"`
}

// DetectBreakingChanges compares two primitive versions and reports any
// backward-incompatible changes to their schemas.
func DetectBreakingChanges(old, new *model.Primitive) []BreakingChange {
	var changes []BreakingChange

	// Check removed input properties
	for name, oldProp := range old.Input.Properties {
		newProp, exists := new.Input.Properties[name]
		if !exists {
			changes = append(changes, BreakingChange{
				Type:    BreakingRemoved,
				Path:    fmt.Sprintf("input.properties.%s", name),
				Message: fmt.Sprintf("Input property %q was removed", name),
			})
			continue
		}
		if oldProp.Type != newProp.Type {
			changes = append(changes, BreakingChange{
				Type:     BreakingTypeChanged,
				Path:     fmt.Sprintf("input.properties.%s.type", name),
				Message:  fmt.Sprintf("Type of input property %q changed", name),
				OldValue: oldProp.Type,
				NewValue: newProp.Type,
			})
		}
	}

	// Check removed output properties
	for name, oldProp := range old.Output.Properties {
		newProp, exists := new.Output.Properties[name]
		if !exists {
			changes = append(changes, BreakingChange{
				Type:    BreakingRemoved,
				Path:    fmt.Sprintf("output.properties.%s", name),
				Message: fmt.Sprintf("Output property %q was removed", name),
			})
			continue
		}
		if oldProp.Type != newProp.Type {
			changes = append(changes, BreakingChange{
				Type:     BreakingTypeChanged,
				Path:     fmt.Sprintf("output.properties.%s.type", name),
				Message:  fmt.Sprintf("Type of output property %q changed", name),
				OldValue: oldProp.Type,
				NewValue: newProp.Type,
			})
		}
	}

	// Check newly required fields
	oldRequired := toSet(old.Input.Required)
	for _, req := range new.Input.Required {
		if !oldRequired[req] {
			changes = append(changes, BreakingChange{
				Type:     BreakingRequiredAdded,
				Path:     fmt.Sprintf("input.required.%s", req),
				Message:  fmt.Sprintf("Input property %q is now required", req),
				NewValue: req,
			})
		}
	}

	// Check removed output events
	oldEvents := toSet(old.Output.Events)
	for _, ev := range old.Output.Events {
		if oldEvents[ev] && !contains(new.Output.Events, ev) {
			changes = append(changes, BreakingChange{
				Type:    BreakingRemoved,
				Path:    fmt.Sprintf("output.events.%s", ev),
				Message: fmt.Sprintf("Output event %q was removed", ev),
			})
		}
	}

	return changes
}

func toSet(items []string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, item := range items {
		m[item] = true
	}
	return m
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
