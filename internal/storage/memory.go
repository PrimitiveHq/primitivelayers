package storage

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// MemoryRegistryStore is the default in-memory registry store.
type MemoryRegistryStore struct {
	mu         sync.RWMutex
	orgs       map[string]*Organization
	primitives map[string]*PublishedPrimitive
	apiKeys    map[string]string
}

// NewMemoryRegistryStore creates a new in-memory registry store.
func NewMemoryRegistryStore() *MemoryRegistryStore {
	return &MemoryRegistryStore{
		orgs:       make(map[string]*Organization),
		primitives: make(map[string]*PublishedPrimitive),
		apiKeys:    make(map[string]string),
	}
}

func (s *MemoryRegistryStore) CreateOrg(org *Organization) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.orgs[org.ID]; exists {
		return fmt.Errorf("organization already exists")
	}
	now := time.Now().UTC()
	org.CreatedAt = now
	org.UpdatedAt = now
	s.orgs[org.ID] = org
	return nil
}

func (s *MemoryRegistryStore) GetOrg(id string) (*Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	org, ok := s.orgs[id]
	if !ok {
		return nil, fmt.Errorf("organization not found")
	}
	return org, nil
}

func (s *MemoryRegistryStore) ListOrgs() ([]*Organization, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Organization, 0, len(s.orgs))
	for _, org := range s.orgs {
		result = append(result, org)
	}
	return result, nil
}

func (s *MemoryRegistryStore) SetAPIKey(apiKey, orgID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apiKeys[apiKey] = orgID
	return nil
}

func (s *MemoryRegistryStore) AuthenticateKey(apiKey string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	orgID, ok := s.apiKeys[apiKey]
	if !ok {
		return "", fmt.Errorf("unauthorized: invalid API key")
	}
	return orgID, nil
}

func (s *MemoryRegistryStore) Publish(orgID string, prims []*primitives.Primitive) (*PublishResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.orgs[orgID]; !ok {
		return nil, fmt.Errorf("organization not found")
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

func (s *MemoryRegistryStore) Get(orgID, primitiveID string) (*PublishedPrimitive, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := orgID + "/" + primitiveID
	pub, ok := s.primitives[key]
	if !ok {
		return nil, fmt.Errorf("primitive not found")
	}
	pub.Downloads++
	return pub, nil
}

func (s *MemoryRegistryStore) Search(req SearchRequest) (*SearchResponse, error) {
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
	sort.Slice(results, func(i, j int) bool {
		return results[j].Score < results[i].Score
	})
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
	}, nil
}

func (s *MemoryRegistryStore) ListByOrg(orgID string) ([]*PublishedPrimitive, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*PublishedPrimitive
	for _, pub := range s.primitives {
		if pub.OrgID == orgID {
			result = append(result, pub)
		}
	}
	return result, nil
}

func (s *MemoryRegistryStore) Close() error { return nil }

func matchScore(query string, p *primitives.Primitive) float64 {
	if query == "" {
		return 1.0
	}
	query = strings.ToLower(query)
	score := 0.0
	if strings.Contains(strings.ToLower(p.ID), query) {
		score += 10.0
	}
	if strings.Contains(strings.ToLower(p.Intent.Primary), query) {
		score += 5.0
	}
	if strings.Contains(strings.ToLower(p.Intent.Description), query) {
		score += 3.0
	}
	if strings.Contains(strings.ToLower(string(p.Kind)), query) {
		score += 2.0
	}
	return score
}

// MemorySnapshotStore is the default in-memory snapshot store.
type MemorySnapshotStore struct {
	mu        sync.RWMutex
	snapshots map[string][]*Snapshot
	retention RetentionPolicy
}

// RetentionPolicy controls snapshot retention.
type RetentionPolicy struct {
	MaxSnapshots int           `json:"max_snapshots"`
	MaxAge       time.Duration `json:"max_age"`
}

// NewMemorySnapshotStore creates a new in-memory snapshot store.
func NewMemorySnapshotStore(retention RetentionPolicy) *MemorySnapshotStore {
	return &MemorySnapshotStore{
		snapshots: make(map[string][]*Snapshot),
		retention: retention,
	}
}

func (s *MemorySnapshotStore) Save(compID string, tree compose.CompositionTree, createdBy, description string) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing := s.snapshots[compID]
	version := 1
	if len(existing) > 0 {
		version = existing[len(existing)-1].Version + 1
	}
	hash := computeHash(tree)
	if len(existing) > 0 && existing[len(existing)-1].Hash == hash {
		return existing[len(existing)-1], nil
	}
	snap := &Snapshot{
		ID:            fmt.Sprintf("%s_v%d", compID, version),
		Version:       version,
		Composition:   tree,
		Hash:          hash,
		CreatedAt:     time.Now().UTC(),
		CreatedBy:     createdBy,
		Description:   description,
		CompositionID: compID,
	}
	s.snapshots[compID] = append(s.snapshots[compID], snap)
	s.applyRetention(compID)
	return snap, nil
}

func (s *MemorySnapshotStore) Get(compID string, version int) (*Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snaps, ok := s.snapshots[compID]
	if !ok {
		return nil, fmt.Errorf("no snapshots found for composition: %s", compID)
	}
	for _, snap := range snaps {
		if snap.Version == version {
			return snap, nil
		}
	}
	return nil, fmt.Errorf("version %d not found for composition: %s", version, compID)
}

func (s *MemorySnapshotStore) Latest(compID string) (*Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snaps, ok := s.snapshots[compID]
	if !ok || len(snaps) == 0 {
		return nil, fmt.Errorf("no snapshots found for composition: %s", compID)
	}
	return snaps[len(snaps)-1], nil
}

func (s *MemorySnapshotStore) List(compID string) ([]*Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snaps := s.snapshots[compID]
	result := make([]*Snapshot, len(snaps))
	copy(result, snaps)
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result, nil
}

func (s *MemorySnapshotStore) Diff(compID string, fromVersion, toVersion int) (*DiffResult, error) {
	from, err := s.Get(compID, fromVersion)
	if err != nil {
		return nil, fmt.Errorf("from version: %w", err)
	}
	to, err := s.Get(compID, toVersion)
	if err != nil {
		return nil, fmt.Errorf("to version: %w", err)
	}
	result := &DiffResult{
		FromVersion: fromVersion,
		ToVersion:   toVersion,
	}
	if from.Composition.Root.Primitive != to.Composition.Root.Primitive {
		result.RootChanged = true
		result.Changes = append(result.Changes, DiffChange{
			Type: "modified",
			Path: "root.primitive",
			Old:  from.Composition.Root.Primitive,
			New:  to.Composition.Root.Primitive,
		})
	}
	fromChildren := collectChildPrimitives(&from.Composition)
	toChildren := collectChildPrimitives(&to.Composition)
	for id := range toChildren {
		if !fromChildren[id] {
			result.Changes = append(result.Changes, DiffChange{Type: "added", Path: "children", New: id})
		}
	}
	for id := range fromChildren {
		if !toChildren[id] {
			result.Changes = append(result.Changes, DiffChange{Type: "removed", Path: "children", Old: id})
		}
	}
	if from.Hash != to.Hash && !result.RootChanged && len(result.Changes) == 0 {
		result.Changes = append(result.Changes, DiffChange{Type: "modified", Path: "config"})
	}
	sort.Slice(result.Changes, func(i, j int) bool {
		return result.Changes[i].Path < result.Changes[j].Path
	})
	return result, nil
}

func (s *MemorySnapshotStore) Restore(compID string, version int) (*compose.CompositionTree, error) {
	snap, err := s.Get(compID, version)
	if err != nil {
		return nil, err
	}
	tree := snap.Composition
	return &tree, nil
}

func (s *MemorySnapshotStore) ListCompositions() ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.snapshots))
	for id := range s.snapshots {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}

func (s *MemorySnapshotStore) Close() error { return nil }

func (s *MemorySnapshotStore) applyRetention(compID string) {
	snaps := s.snapshots[compID]
	if s.retention.MaxAge > 0 {
		cutoff := time.Now().Add(-s.retention.MaxAge)
		filtered := make([]*Snapshot, 0)
		for _, snap := range snaps {
			if snap.CreatedAt.After(cutoff) {
				filtered = append(filtered, snap)
			}
		}
		snaps = filtered
	}
	if s.retention.MaxSnapshots > 0 && len(snaps) > s.retention.MaxSnapshots {
		snaps = snaps[len(snaps)-s.retention.MaxSnapshots:]
	}
	s.snapshots[compID] = snaps
}

// MemoryPolicyStore is the default in-memory policy store.
type MemoryPolicyStore struct {
	mu       sync.RWMutex
	policies map[string]*Policy
	audit    []AuditEntry
	maxAudit int
}

// NewMemoryPolicyStore creates a new in-memory policy store.
func NewMemoryPolicyStore() *MemoryPolicyStore {
	return &MemoryPolicyStore{
		policies: make(map[string]*Policy),
		maxAudit: 10000,
	}
}

func (s *MemoryPolicyStore) AddPolicy(p *Policy) error {
	if p.ID == "" || p.Name == "" {
		return fmt.Errorf("policy id and name are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	s.policies[p.ID] = p
	return nil
}

func (s *MemoryPolicyStore) UpdatePolicy(p *Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.policies[p.ID]; !ok {
		return fmt.Errorf("policy not found: %s", p.ID)
	}
	p.UpdatedAt = time.Now().UTC()
	s.policies[p.ID] = p
	return nil
}

func (s *MemoryPolicyStore) RemovePolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.policies, id)
	return nil
}

func (s *MemoryPolicyStore) GetPolicy(id string) (*Policy, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.policies[id]
	return p, ok, nil
}

func (s *MemoryPolicyStore) ListPolicies() ([]*Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Policy, 0, len(s.policies))
	for _, p := range s.policies {
		result = append(result, p)
	}
	return result, nil
}

func (s *MemoryPolicyStore) AddAuditEntry(entry *AuditEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = append(s.audit, *entry)
	if len(s.audit) > s.maxAudit {
		s.audit = s.audit[len(s.audit)-s.maxAudit:]
	}
	return nil
}

func (s *MemoryPolicyStore) AuditLog(limit int) ([]AuditEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.audit) {
		limit = len(s.audit)
	}
	start := len(s.audit) - limit
	result := make([]AuditEntry, limit)
	copy(result, s.audit[start:])
	return result, nil
}

func (s *MemoryPolicyStore) Close() error { return nil }

func computeHash(tree compose.CompositionTree) string {
	data, _ := json.Marshal(tree)
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash[:8])
}

func collectChildPrimitives(tree *compose.CompositionTree) map[string]bool {
	result := make(map[string]bool)
	for _, child := range tree.Root.Children {
		collectChildPrimitivesRecursive(&child, result)
	}
	return result
}

func collectChildPrimitivesRecursive(child *compose.ChildAssignment, result map[string]bool) {
	result[child.Primitive] = true
	for i := range child.Children {
		collectChildPrimitivesRecursive(&child.Children[i], result)
	}
}
