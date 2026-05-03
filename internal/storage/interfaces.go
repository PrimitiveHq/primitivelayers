// Package storage defines pluggable persistence interfaces for registry,
// snapshot, and policy data, along with a SQLite reference implementation.
package storage

import (
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// RegistryStore defines persistence operations for the hosted registry.
type RegistryStore interface {
	CreateOrg(org *Organization) error
	GetOrg(id string) (*Organization, error)
	ListOrgs() ([]*Organization, error)
	SetAPIKey(apiKey, orgID string) error
	AuthenticateKey(apiKey string) (string, error)
	Publish(orgID string, prims []*primitives.Primitive) (*PublishResponse, error)
	Get(orgID, primitiveID string) (*PublishedPrimitive, error)
	Search(req SearchRequest) (*SearchResponse, error)
	ListByOrg(orgID string) ([]*PublishedPrimitive, error)
	Close() error
}

// SnapshotStore defines persistence operations for composition snapshots.
type SnapshotStore interface {
	Save(compID string, tree compose.CompositionTree, createdBy, description string) (*Snapshot, error)
	Get(compID string, version int) (*Snapshot, error)
	Latest(compID string) (*Snapshot, error)
	List(compID string) ([]*Snapshot, error)
	Diff(compID string, fromVersion, toVersion int) (*DiffResult, error)
	Restore(compID string, version int) (*compose.CompositionTree, error)
	ListCompositions() ([]string, error)
	Close() error
}

// PolicyStore defines persistence operations for governance policies.
type PolicyStore interface {
	AddPolicy(p *Policy) error
	UpdatePolicy(p *Policy) error
	RemovePolicy(id string) error
	GetPolicy(id string) (*Policy, bool, error)
	ListPolicies() ([]*Policy, error)
	AddAuditEntry(entry *AuditEntry) error
	AuditLog(limit int) ([]AuditEntry, error)
	Close() error
}

// Organization represents a registry organization.
type Organization struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PublishedPrimitive wraps a primitive with registry metadata.
type PublishedPrimitive struct {
	Primitive   *primitives.Primitive `json:"primitive"`
	OrgID       string                `json:"org_id"`
	PublishedAt time.Time             `json:"published_at"`
	Downloads   int64                 `json:"downloads"`
}

// PublishResponse is the result of publishing primitives.
type PublishResponse struct {
	Published int      `json:"published"`
	Errors    []string `json:"errors,omitempty"`
}

// SearchRequest defines search parameters for the registry.
type SearchRequest struct {
	Query   string `json:"query"`
	Kind    string `json:"kind,omitempty"`
	OrgID   string `json:"org_id,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}

// SearchResponse contains paginated search results.
type SearchResponse struct {
	Results []SearchResult `json:"results"`
	Total   int            `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
}

// SearchResult is a single search result entry.
type SearchResult struct {
	Primitive *primitives.Primitive `json:"primitive"`
	OrgID     string                `json:"org_id"`
	OrgName   string                `json:"org_name"`
	Score     float64               `json:"score"`
}

// Snapshot is a versioned, immutable composition state.
type Snapshot struct {
	ID            string                  `json:"id"`
	Version       int                     `json:"version"`
	Composition   compose.CompositionTree `json:"composition"`
	Hash          string                  `json:"hash"`
	CreatedAt     time.Time               `json:"created_at"`
	CreatedBy     string                  `json:"created_by,omitempty"`
	Description   string                  `json:"description,omitempty"`
	CompositionID string                  `json:"composition_id,omitempty"`
	Tags          []string                `json:"tags,omitempty"`
}

// DiffResult describes differences between two snapshots.
type DiffResult struct {
	FromVersion int          `json:"from_version"`
	ToVersion   int          `json:"to_version"`
	Changes     []DiffChange `json:"changes"`
	RootChanged bool         `json:"root_changed"`
}

// DiffChange describes a single change between snapshots.
type DiffChange struct {
	Type string `json:"type"`
	Path string `json:"path"`
	Old  string `json:"old,omitempty"`
	New  string `json:"new,omitempty"`
}

// Policy is a named collection of governance rules.
type Policy struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Rules       []Rule    `json:"rules"`
	Enabled     bool      `json:"enabled"`
	Tags        []string  `json:"tags,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Rule is a single policy rule with conditions and an effect.
type Rule struct {
	ID          string      `json:"id"`
	Description string      `json:"description,omitempty"`
	Effect      string      `json:"effect"`
	Conditions  []Condition `json:"conditions"`
	Priority    int         `json:"priority,omitempty"`
}

// Condition specifies a condition for a policy rule.
type Condition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
}

// AuditEntry is a log entry for policy evaluation.
type AuditEntry struct {
	ID            string    `json:"id"`
	Timestamp     time.Time `json:"timestamp"`
	CompositionID string    `json:"composition_id,omitempty"`
	UserRole      string    `json:"user_role,omitempty"`
	Decision      string    `json:"decision"`
	Violations    int       `json:"violations"`
	PoliciesEval  int       `json:"policies_evaluated"`
}
