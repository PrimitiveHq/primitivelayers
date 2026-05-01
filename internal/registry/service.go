package registry

import (
	"fmt"
	"sync"

	"github.com/primitivelayers/primitivelayers/internal/model"
)

// Service manages primitive sets and their published versions.
type Service struct {
	mu         sync.RWMutex
	publishers map[string]*model.Publisher
	sets       map[string]*model.PrimitiveSet
	primitives map[string]*model.Primitive            // id -> latest
	versions   map[string]map[string]*model.Primitive // id -> version -> prim
}

// NewService creates a new registry service.
func NewService() *Service {
	return &Service{
		publishers: make(map[string]*model.Publisher),
		sets:       make(map[string]*model.PrimitiveSet),
		primitives: make(map[string]*model.Primitive),
		versions:   make(map[string]map[string]*model.Primitive),
	}
}

// RegisterPublisher adds a publisher.
func (s *Service) RegisterPublisher(pub *model.Publisher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.publishers[pub.ID] = pub
}

// PublishSet publishes a primitive set and indexes its primitives.
func (s *Service) PublishSet(set *model.PrimitiveSet) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.publishers[set.PublisherID]; !ok {
		return fmt.Errorf("publisher %q not registered", set.PublisherID)
	}

	s.sets[set.ID] = set

	for i := range set.Primitives {
		p := &set.Primitives[i]
		if s.versions[p.ID] == nil {
			s.versions[p.ID] = make(map[string]*model.Primitive)
		}
		s.versions[p.ID][p.Version] = p
		s.primitives[p.ID] = p
	}
	return nil
}

// GetPrimitive returns the latest version of a primitive by ID.
func (s *Service) GetPrimitive(id string) (*model.Primitive, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.primitives[id]
	return p, ok
}

// GetPrimitiveVersion returns a specific version of a primitive.
func (s *Service) GetPrimitiveVersion(id, version string) (*model.Primitive, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	vs, ok := s.versions[id]
	if !ok {
		return nil, false
	}
	p, ok := vs[version]
	return p, ok
}

// ListPrimitives returns all latest primitives.
func (s *Service) ListPrimitives() []*model.Primitive {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*model.Primitive, 0, len(s.primitives))
	for _, p := range s.primitives {
		result = append(result, p)
	}
	return result
}

// ListSets returns all published primitive sets.
func (s *Service) ListSets() []*model.PrimitiveSet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*model.PrimitiveSet, 0, len(s.sets))
	for _, set := range s.sets {
		result = append(result, set)
	}
	return result
}

// GetSet returns a primitive set by ID.
func (s *Service) GetSet(id string) (*model.PrimitiveSet, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	set, ok := s.sets[id]
	return set, ok
}
