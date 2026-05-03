// Package registry implements the hosted primitive registry service
// for publishing, versioning, searching, and discovering primitive sets
// across organizations.
package registry

import (
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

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

// PublishRequest is the API request for publishing a primitive set.
type PublishRequest struct {
	OrgID      string                 `json:"org_id"`
	Primitives []*primitives.Primitive `json:"primitives"`
}

// PublishResponse is the API response after publishing.
type PublishResponse struct {
	Published int      `json:"published"`
	Errors    []string `json:"errors,omitempty"`
}

// SearchRequest is the API request for searching the registry.
type SearchRequest struct {
	Query   string `json:"query"`
	Kind    string `json:"kind,omitempty"`
	OrgID   string `json:"org_id,omitempty"`
	Page    int    `json:"page,omitempty"`
	PerPage int    `json:"per_page,omitempty"`
}

// SearchResponse is the API response for search results.
type SearchResponse struct {
	Results []SearchResult `json:"results"`
	Total   int            `json:"total"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
}

// SearchResult is a single search result.
type SearchResult struct {
	Primitive *primitives.Primitive `json:"primitive"`
	OrgID     string                `json:"org_id"`
	OrgName   string                `json:"org_name"`
	Score     float64               `json:"score"`
}

// Store is the in-memory registry store (production would use PostgreSQL).
type Store struct {
	mu          sync.RWMutex
	orgs        map[string]*Organization
	primitives  map[string]*PublishedPrimitive // key: orgID/primitiveID
	apiKeys     map[string]string              // key: apiKey, value: orgID
}

// NewStore creates a new in-memory registry store.
func NewStore() *Store {
	return &Store{
		orgs:       make(map[string]*Organization),
		primitives: make(map[string]*PublishedPrimitive),
		apiKeys:    make(map[string]string),
	}
}

// CreateOrg creates a new organization.
func (s *Store) CreateOrg(org *Organization) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.orgs[org.ID]; exists {
		return ErrOrgExists
	}

	now := time.Now().UTC()
	org.CreatedAt = now
	org.UpdatedAt = now
	s.orgs[org.ID] = org
	return nil
}

// GetOrg returns an organization by ID.
func (s *Store) GetOrg(id string) (*Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	org, ok := s.orgs[id]
	if !ok {
		return nil, ErrOrgNotFound
	}
	return org, nil
}

// SetAPIKey associates an API key with an organization.
func (s *Store) SetAPIKey(apiKey, orgID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apiKeys[apiKey] = orgID
}

// AuthenticateKey validates an API key and returns the org ID.
func (s *Store) AuthenticateKey(apiKey string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orgID, ok := s.apiKeys[apiKey]
	if !ok {
		return "", ErrUnauthorized
	}
	return orgID, nil
}

// Publish publishes a set of primitives for an organization.
func (s *Store) Publish(orgID string, prims []*primitives.Primitive) (*PublishResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.orgs[orgID]; !ok {
		return nil, ErrOrgNotFound
	}

	resp := &PublishResponse{}
	now := time.Now().UTC()

	for _, p := range prims {
		if errs := p.Validate(); len(errs) > 0 {
			resp.Errors = append(resp.Errors, errs[0].Message)
			continue
		}

		key := orgID + "/" + p.ID
		s.primitives[key] = &PublishedPrimitive{
			Primitive:   p,
			OrgID:       orgID,
			PublishedAt: now,
		}
		resp.Published++
	}

	return resp, nil
}

// Get retrieves a published primitive by org and ID.
func (s *Store) Get(orgID, primitiveID string) (*PublishedPrimitive, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := orgID + "/" + primitiveID
	pub, ok := s.primitives[key]
	if !ok {
		return nil, ErrNotFound
	}

	pub.Downloads++
	return pub, nil
}

// Search performs a full-text search over published primitives.
func (s *Store) Search(req SearchRequest) *SearchResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage < 1 || req.PerPage > 100 {
		req.PerPage = 20
	}

	var results []SearchResult

	for _, pub := range s.primitives {
		if req.OrgID != "" && pub.OrgID != req.OrgID {
			continue
		}
		if req.Kind != "" && string(pub.Primitive.Kind) != req.Kind {
			continue
		}

		score := matchScore(req.Query, pub.Primitive)
		if score > 0 || req.Query == "" {
			orgName := ""
			if org, ok := s.orgs[pub.OrgID]; ok {
				orgName = org.Name
			}
			results = append(results, SearchResult{
				Primitive: pub.Primitive,
				OrgID:     pub.OrgID,
				OrgName:   orgName,
				Score:     score,
			})
		}
	}

	// Sort by score descending
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Score > results[i].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	total := len(results)
	start := (req.Page - 1) * req.PerPage
	if start >= total {
		results = nil
	} else {
		end := start + req.PerPage
		if end > total {
			end = total
		}
		results = results[start:end]
	}

	if results == nil {
		results = []SearchResult{}
	}

	return &SearchResponse{
		Results: results,
		Total:   total,
		Page:    req.Page,
		PerPage: req.PerPage,
	}
}

// ListByOrg lists all primitives published by an organization.
func (s *Store) ListByOrg(orgID string) []*PublishedPrimitive {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*PublishedPrimitive
	for _, pub := range s.primitives {
		if pub.OrgID == orgID {
			result = append(result, pub)
		}
	}
	return result
}
