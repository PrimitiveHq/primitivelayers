package version

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
)

// TransformationType describes the kind of field-level transformation in a migration.
type TransformationType string

const (
	TransformRename        TransformationType = "rename"
	TransformTypeCoerce    TransformationType = "type_coerce"
	TransformDefaultFill   TransformationType = "default_fill"
	TransformRemove        TransformationType = "remove"
	TransformAdd           TransformationType = "add"
	TransformPortRename    TransformationType = "port_rename"
	TransformPortAdd       TransformationType = "port_add"
	TransformPortRemove    TransformationType = "port_remove"
	TransformConstraintMod TransformationType = "constraint_modify"
)

// FieldTransformation describes a single field-level change in a migration plan.
type FieldTransformation struct {
	Type         TransformationType `json:"type"`
	Path         string             `json:"path"`
	OldName      string             `json:"old_name,omitempty"`
	NewName      string             `json:"new_name,omitempty"`
	OldType      string             `json:"old_type,omitempty"`
	NewType      string             `json:"new_type,omitempty"`
	DefaultValue interface{}        `json:"default_value,omitempty"`
	Description  string             `json:"description,omitempty"`
}

// MigrationPlan describes a complete set of transformations to migrate compositions
// from one schema version to another.
type MigrationPlan struct {
	ID              string                `json:"id"`
	PrimitiveID     string                `json:"primitive_id"`
	FromVersion     string                `json:"from_version"`
	ToVersion       string                `json:"to_version"`
	Transformations []FieldTransformation `json:"transformations"`
	Breaking        bool                  `json:"breaking"`
	AutoMigratable  bool                  `json:"auto_migratable"`
	CreatedAt       time.Time             `json:"created_at"`
	Description     string                `json:"description,omitempty"`
}

// MigrationResult contains the outcome of applying a migration.
type MigrationResult struct {
	Success        bool                    `json:"success"`
	CompositionID  string                  `json:"composition_id"`
	Applied        int                     `json:"applied"`
	Skipped        int                     `json:"skipped"`
	Errors         []string                `json:"errors,omitempty"`
	Warnings       []string                `json:"warnings,omitempty"`
	Before         *compose.CompositionTree `json:"before,omitempty"`
	After          *compose.CompositionTree `json:"after,omitempty"`
	DryRun         bool                    `json:"dry_run"`
}

// GenerateMigrationPlan creates a migration plan from detected changes between
// two primitive versions. It produces field-level transformations for non-breaking
// changes that can be auto-migrated.
func GenerateMigrationPlan(changes []Change, primitiveID, fromVersion, toVersion string) *MigrationPlan {
	plan := &MigrationPlan{
		ID:          fmt.Sprintf("mig_%s_%s_%s", primitiveID, fromVersion, toVersion),
		PrimitiveID: primitiveID,
		FromVersion: fromVersion,
		ToVersion:   toVersion,
		CreatedAt:   time.Now().UTC(),
	}

	autoMigratable := true
	for _, change := range changes {
		t := changeToTransformation(change)
		plan.Transformations = append(plan.Transformations, t)

		if change.Type == ChangeMajor {
			plan.Breaking = true
			// Removed fields and newly required fields without defaults are not auto-migratable
			if t.Type == TransformRemove || (t.Type == TransformAdd && t.DefaultValue == nil) {
				autoMigratable = false
			}
		}
	}

	plan.AutoMigratable = autoMigratable
	plan.Description = fmt.Sprintf("Migration plan for %s: %s → %s (%d transformations)",
		primitiveID, fromVersion, toVersion, len(plan.Transformations))

	return plan
}

func changeToTransformation(change Change) FieldTransformation {
	t := FieldTransformation{
		Path:        change.Path,
		Description: change.Description,
	}

	switch {
	case contains([]string{"schema.config.properties"}, extractPathPrefix(change.Path)) && change.Type == ChangeMajor:
		if containsStr(change.Description, "Removed") {
			t.Type = TransformRemove
		} else if containsStr(change.Description, "Added required") {
			t.Type = TransformAdd
		} else if containsStr(change.Description, "Made") && containsStr(change.Description, "required") {
			t.Type = TransformTypeCoerce
		} else {
			t.Type = TransformRemove
		}
	case containsStr(change.Description, "Added optional"):
		t.Type = TransformDefaultFill
	case containsStr(change.Description, "Added output port") || containsStr(change.Description, "Added event"):
		t.Type = TransformPortAdd
	case containsStr(change.Description, "Removed input port") || containsStr(change.Description, "Removed output port"):
		t.Type = TransformPortRemove
	case containsStr(change.Description, "Removed event"):
		t.Type = TransformPortRemove
	case containsStr(change.Description, "Added") && containsStr(change.Description, "allowed_in"):
		t.Type = TransformConstraintMod
	case containsStr(change.Description, "Removed") && containsStr(change.Description, "allowed_in"):
		t.Type = TransformConstraintMod
	case containsStr(change.Description, "Changed intent"):
		t.Type = TransformConstraintMod
	default:
		t.Type = TransformDefaultFill
	}

	return t
}

func extractPathPrefix(path string) string {
	parts := splitPath(path)
	if len(parts) >= 2 {
		return parts[0] + "." + parts[1]
	}
	return path
}

func splitPath(path string) []string {
	var parts []string
	current := ""
	for _, c := range path {
		if c == '.' {
			if current != "" {
				parts = append(parts, current)
			}
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && searchStr(s, substr)
}

func searchStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Migrate applies a migration plan to a composition tree. If dryRun is true,
// it returns the result without modifying the original composition.
func Migrate(tree *compose.CompositionTree, plan *MigrationPlan, dryRun bool) *MigrationResult {
	result := &MigrationResult{
		CompositionID: "",
		DryRun:        dryRun,
	}

	if tree.Metadata != nil && tree.Metadata.Name != "" {
		result.CompositionID = tree.Metadata.Name
	}

	// Deep copy the tree for migration
	data, err := json.Marshal(tree)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("failed to serialize composition: %v", err))
		return result
	}

	var workTree compose.CompositionTree
	if err := json.Unmarshal(data, &workTree); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("failed to deserialize composition: %v", err))
		return result
	}

	result.Before = tree

	for _, transform := range plan.Transformations {
		applied, warning := applyTransformation(&workTree, transform, plan.PrimitiveID)
		if applied {
			result.Applied++
		} else {
			result.Skipped++
		}
		if warning != "" {
			result.Warnings = append(result.Warnings, warning)
		}
	}

	result.After = &workTree
	result.Success = len(result.Errors) == 0

	return result
}

// applyTransformation applies a single field transformation to a composition tree.
// Returns true if applied, and an optional warning message.
func applyTransformation(tree *compose.CompositionTree, t FieldTransformation, primitiveID string) (bool, string) {
	applied := false

	// Apply to root if it matches
	if tree.Root.Primitive == primitiveID {
		if applyToConfig(tree.Root.Config, t) {
			applied = true
		}
	}

	// Apply to all children recursively
	for i := range tree.Root.Children {
		if applyToChild(&tree.Root.Children[i], t, primitiveID) {
			applied = true
		}
	}

	if !applied {
		return false, fmt.Sprintf("transformation %s at %s: no matching instances of %s found",
			t.Type, t.Path, primitiveID)
	}
	return true, ""
}

func applyToChild(child *compose.ChildAssignment, t FieldTransformation, primitiveID string) bool {
	applied := false
	if child.Primitive == primitiveID {
		if applyToConfig(child.Config, t) {
			applied = true
		}
	}
	for i := range child.Children {
		if applyToChild(&child.Children[i], t, primitiveID) {
			applied = true
		}
	}
	return applied
}

func applyToConfig(config map[string]interface{}, t FieldTransformation) bool {
	if config == nil {
		return false
	}

	switch t.Type {
	case TransformRename:
		if t.OldName != "" && t.NewName != "" {
			if v, ok := config[t.OldName]; ok {
				config[t.NewName] = v
				delete(config, t.OldName)
				return true
			}
		}
	case TransformDefaultFill:
		if t.DefaultValue != nil {
			parts := splitPath(t.Path)
			if len(parts) > 0 {
				key := parts[len(parts)-1]
				if _, exists := config[key]; !exists {
					config[key] = t.DefaultValue
					return true
				}
			}
		}
	case TransformRemove:
		parts := splitPath(t.Path)
		if len(parts) > 0 {
			key := parts[len(parts)-1]
			if _, exists := config[key]; exists {
				delete(config, key)
				return true
			}
		}
	case TransformTypeCoerce:
		// Mark as applied; actual coercion depends on specific type mapping
		return true
	case TransformAdd, TransformPortAdd, TransformPortRemove, TransformConstraintMod:
		// These transformations affect schema/ports, not config directly
		return true
	}

	return false
}

// SaveMigrationPlan serializes a migration plan to JSON.
func SaveMigrationPlan(plan *MigrationPlan) ([]byte, error) {
	return json.MarshalIndent(plan, "", "  ")
}

// LoadMigrationPlan deserializes a migration plan from JSON.
func LoadMigrationPlan(data []byte) (*MigrationPlan, error) {
	var plan MigrationPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, fmt.Errorf("invalid migration plan: %w", err)
	}
	if plan.PrimitiveID == "" {
		return nil, fmt.Errorf("migration plan missing primitive_id")
	}
	return &plan, nil
}
