// Package snapshot implements versioned composition snapshots with
// diff, rollback, and configurable retention policies.
package snapshot

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
)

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

// DiffResult describes the differences between two snapshots.
type DiffResult struct {
	FromVersion int          `json:"from_version"`
	ToVersion   int          `json:"to_version"`
	Changes     []DiffChange `json:"changes"`
	RootChanged bool         `json:"root_changed"`
}

// DiffChange describes a single change between snapshots.
type DiffChange struct {
	Type string `json:"type"` // "added", "removed", "modified"
	Path string `json:"path"`
	Old  string `json:"old,omitempty"`
	New  string `json:"new,omitempty"`
}

// RetentionPolicy controls how snapshots are retained.
type RetentionPolicy struct {
	MaxSnapshots int           `json:"max_snapshots"` // 0 = unlimited
	MaxAge       time.Duration `json:"max_age"`       // 0 = no age limit
}

// Store manages snapshot persistence and retrieval.
type Store struct {
	mu        sync.RWMutex
	snapshots map[string][]*Snapshot // key: composition name/id
	retention RetentionPolicy
}

// NewStore creates a new snapshot store with the given retention policy.
func NewStore(retention RetentionPolicy) *Store {
	return &Store{
		snapshots: make(map[string][]*Snapshot),
		retention: retention,
	}
}

// Save creates a new snapshot for the given composition.
func (s *Store) Save(compID string, tree compose.CompositionTree, createdBy, description string) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing := s.snapshots[compID]
	version := 1
	if len(existing) > 0 {
		version = existing[len(existing)-1].Version + 1
	}

	hash := computeHash(tree)

	// Skip if identical to last snapshot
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

// Get retrieves a specific snapshot by composition ID and version.
func (s *Store) Get(compID string, version int) (*Snapshot, error) {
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

// Latest returns the most recent snapshot for a composition.
func (s *Store) Latest(compID string) (*Snapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snaps, ok := s.snapshots[compID]
	if !ok || len(snaps) == 0 {
		return nil, fmt.Errorf("no snapshots found for composition: %s", compID)
	}

	return snaps[len(snaps)-1], nil
}

// List returns all snapshots for a composition, newest first.
func (s *Store) List(compID string) []*Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snaps := s.snapshots[compID]
	result := make([]*Snapshot, len(snaps))
	copy(result, snaps)

	// Reverse for newest first
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return result
}

// Diff computes differences between two versions of a composition.
func (s *Store) Diff(compID string, fromVersion, toVersion int) (*DiffResult, error) {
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

	// Compare root primitives
	if from.Composition.Root.Primitive != to.Composition.Root.Primitive {
		result.RootChanged = true
		result.Changes = append(result.Changes, DiffChange{
			Type: "modified",
			Path: "root.primitive",
			Old:  from.Composition.Root.Primitive,
			New:  to.Composition.Root.Primitive,
		})
	}

	// Compare children
	fromChildren := collectChildPrimitives(&from.Composition)
	toChildren := collectChildPrimitives(&to.Composition)

	for id := range toChildren {
		if _, exists := fromChildren[id]; !exists {
			result.Changes = append(result.Changes, DiffChange{
				Type: "added",
				Path: "children",
				New:  id,
			})
		}
	}
	for id := range fromChildren {
		if _, exists := toChildren[id]; !exists {
			result.Changes = append(result.Changes, DiffChange{
				Type: "removed",
				Path: "children",
				Old:  id,
			})
		}
	}

	// Compare hashes for config changes
	if from.Hash != to.Hash && !result.RootChanged && len(result.Changes) == 0 {
		result.Changes = append(result.Changes, DiffChange{
			Type: "modified",
			Path: "config",
		})
	}

	// Sort changes for deterministic output
	sort.Slice(result.Changes, func(i, j int) bool {
		return result.Changes[i].Path < result.Changes[j].Path
	})

	return result, nil
}

// Restore returns the composition tree from a specific snapshot version.
func (s *Store) Restore(compID string, version int) (*compose.CompositionTree, error) {
	snap, err := s.Get(compID, version)
	if err != nil {
		return nil, err
	}
	tree := snap.Composition
	return &tree, nil
}

// ListCompositions returns all composition IDs that have snapshots.
func (s *Store) ListCompositions() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := make([]string, 0, len(s.snapshots))
	for id := range s.snapshots {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (s *Store) applyRetention(compID string) {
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
