package model

import "time"

// PrimitiveType represents the category of a primitive.
type PrimitiveType string

const (
	PrimitiveTypeUI        PrimitiveType = "ui"
	PrimitiveTypeLogic     PrimitiveType = "logic"
	PrimitiveTypeData      PrimitiveType = "data"
	PrimitiveTypeComposite PrimitiveType = "composite"
)

// Primitive is the internal domain type used by the persistence and composition engine.
// For the public SDK type, see pkg/primitives.Primitive and docs/architecture.md#dual-model-system.
type Primitive struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	Type        PrimitiveType           `json:"type"`
	Version     string                  `json:"version"`
	Description string                  `json:"description,omitempty"`
	Input       InputSchema             `json:"input"`
	Output      OutputSchema            `json:"output"`
	Constraints []ComposabilityConstraint `json:"constraints,omitempty"`
	Layout      *LayoutConstraint       `json:"layout,omitempty"`
	Tags        []string                `json:"tags,omitempty"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
}

// PrimitiveVersion tracks a specific published version of a primitive.
type PrimitiveVersion struct {
	PrimitiveID string    `json:"primitive_id"`
	Version     string    `json:"version"`
	Schema      Primitive `json:"schema"`
	Changelog   string    `json:"changelog,omitempty"`
	PublishedAt time.Time `json:"published_at"`
	Deprecated  bool      `json:"deprecated"`
}

// InputSchema describes the data a primitive accepts.
type InputSchema struct {
	Properties map[string]SchemaProperty `json:"properties,omitempty"`
	Required   []string                  `json:"required,omitempty"`
}

// OutputSchema describes the data a primitive produces.
type OutputSchema struct {
	Properties map[string]SchemaProperty `json:"properties,omitempty"`
	Events     []string                  `json:"events,omitempty"`
}

// SchemaProperty describes a single property in an input/output schema.
type SchemaProperty struct {
	Type        string      `json:"type"`
	Description string      `json:"description,omitempty"`
	Default     interface{} `json:"default,omitempty"`
	Enum        []string    `json:"enum,omitempty"`
	Minimum     *float64    `json:"minimum,omitempty"`
	Maximum     *float64    `json:"maximum,omitempty"`
}

// ComposabilityConstraint governs how a primitive may be combined with others.
type ComposabilityConstraint struct {
	Type         string   `json:"type"`          // "requires", "conflicts", "allowed_children", "allowed_parents"
	PrimitiveIDs []string `json:"primitive_ids"`
	Description  string   `json:"description,omitempty"`
}

// LayoutConstraint governs the visual placement rules for a UI primitive.
type LayoutConstraint struct {
	MinWidth     *int   `json:"min_width,omitempty"`
	MaxWidth     *int   `json:"max_width,omitempty"`
	MinHeight    *int   `json:"min_height,omitempty"`
	MaxHeight    *int   `json:"max_height,omitempty"`
	MaxInstances *int   `json:"max_instances,omitempty"`
	Position     string `json:"position,omitempty"` // "any", "top", "bottom", "sidebar"
}
