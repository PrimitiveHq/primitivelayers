package model

import "time"

// Publisher represents an entity that publishes primitive sets.
type Publisher struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	URL       string    `json:"url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// PrimitiveSet is a versioned collection of primitives published together.
type PrimitiveSet struct {
	ID          string      `json:"id"`
	PublisherID string      `json:"publisher_id"`
	Name        string      `json:"name"`
	Version     string      `json:"version"`
	Description string      `json:"description,omitempty"`
	Primitives  []Primitive `json:"primitives"`
	CreatedAt   time.Time   `json:"created_at"`
}

// RegistryEntry is the searchable catalog record for a primitive set.
type RegistryEntry struct {
	SetID       string    `json:"set_id"`
	Publisher   string    `json:"publisher"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Description string    `json:"description,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	Downloads   int64     `json:"downloads"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
