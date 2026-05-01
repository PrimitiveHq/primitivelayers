package model

import "time"

// Composition represents a composed arrangement of primitives.
type Composition struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Children    []CompositionChild `json:"children"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// CompositionChild is a single primitive instance within a composition.
type CompositionChild struct {
	PrimitiveID string                 `json:"primitive_id"`
	Version     string                 `json:"version,omitempty"`
	InstanceID  string                 `json:"instance_id"`
	Config      map[string]interface{} `json:"config,omitempty"`
	Position    *LayoutPosition        `json:"position,omitempty"`
	Children    []CompositionChild     `json:"children,omitempty"`
}

// LayoutPosition defines the spatial placement of a child in a composition.
type LayoutPosition struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ValidationResult holds the outcome of validating a composition.
type ValidationResult struct {
	Valid    bool                `json:"valid"`
	Errors   []ValidationError   `json:"errors,omitempty"`
	Warnings []ValidationWarning `json:"warnings,omitempty"`
}

// ValidationError describes a blocking validation failure.
type ValidationError struct {
	Code       string `json:"code"`
	Path       string `json:"path"`
	Message    string `json:"message"`
	PrimitiveID string `json:"primitive_id,omitempty"`
}

// ValidationWarning describes a non-blocking validation concern.
type ValidationWarning struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}
