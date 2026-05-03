package registry

import (
	"sync"
	"testing"

	"github.com/primitivelayers/primitivelayers/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestPublisher() *model.Publisher {
	return &model.Publisher{ID: "pub-1", Name: "Test Publisher", Email: "test@example.com"}
}

func newTestSet(id, publisherID string, prims ...model.Primitive) *model.PrimitiveSet {
	return &model.PrimitiveSet{
		ID:          id,
		PublisherID: publisherID,
		Name:        "test-set",
		Version:     "1.0.0",
		Primitives:  prims,
	}
}

func TestPublishSet(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(s *Service)
		set         *model.PrimitiveSet
		wantErr     bool
		errContains string
	}{
		{
			name: "success with registered publisher",
			setup: func(s *Service) {
				s.RegisterPublisher(newTestPublisher())
			},
			set: newTestSet("set-1", "pub-1", model.Primitive{
				ID: "prim-a", Version: "1.0.0", Name: "Prim A",
			}),
			wantErr: false,
		},
		{
			name:        "error with unregistered publisher",
			setup:       func(s *Service) {},
			set:         newTestSet("set-1", "unknown-pub"),
			wantErr:     true,
			errContains: "not registered",
		},
		{
			name: "indexes multiple primitives",
			setup: func(s *Service) {
				s.RegisterPublisher(newTestPublisher())
			},
			set: newTestSet("set-2", "pub-1",
				model.Primitive{ID: "prim-x", Version: "1.0.0", Name: "X"},
				model.Primitive{ID: "prim-y", Version: "2.0.0", Name: "Y"},
			),
			wantErr: false,
		},
		{
			name: "overwrites existing set",
			setup: func(s *Service) {
				s.RegisterPublisher(newTestPublisher())
				_ = s.PublishSet(newTestSet("set-1", "pub-1", model.Primitive{
					ID: "prim-old", Version: "0.1.0", Name: "Old",
				}))
			},
			set: newTestSet("set-1", "pub-1", model.Primitive{
				ID: "prim-new", Version: "1.0.0", Name: "New",
			}),
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService()
			tc.setup(svc)

			err := svc.PublishSet(tc.set)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errContains)
			} else {
				require.NoError(t, err)
				// Verify set is stored
				got, ok := svc.GetSet(tc.set.ID)
				require.True(t, ok)
				assert.Equal(t, tc.set.ID, got.ID)
			}
		})
	}
}

func TestGetPrimitive(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(s *Service)
		id      string
		wantOK  bool
		wantID  string
		wantVer string
	}{
		{
			name: "returns latest version",
			setup: func(s *Service) {
				s.RegisterPublisher(newTestPublisher())
				_ = s.PublishSet(newTestSet("s1", "pub-1", model.Primitive{
					ID: "widget", Version: "2.0.0", Name: "Widget",
				}))
			},
			id:      "widget",
			wantOK:  true,
			wantID:  "widget",
			wantVer: "2.0.0",
		},
		{
			name:   "returns false for unknown id",
			setup:  func(s *Service) {},
			id:     "nonexistent",
			wantOK: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService()
			tc.setup(svc)

			p, ok := svc.GetPrimitive(tc.id)
			assert.Equal(t, tc.wantOK, ok)
			if tc.wantOK {
				require.NotNil(t, p)
				assert.Equal(t, tc.wantID, p.ID)
				assert.Equal(t, tc.wantVer, p.Version)
			}
		})
	}
}

func TestGetPrimitiveVersion(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(s *Service)
		id      string
		version string
		wantOK  bool
	}{
		{
			name: "returns specific version",
			setup: func(s *Service) {
				s.RegisterPublisher(newTestPublisher())
				_ = s.PublishSet(newTestSet("s1", "pub-1",
					model.Primitive{ID: "btn", Version: "1.0.0", Name: "Btn v1"},
					model.Primitive{ID: "btn", Version: "2.0.0", Name: "Btn v2"},
				))
			},
			id:      "btn",
			version: "1.0.0",
			wantOK:  true,
		},
		{
			name: "returns false for unknown version",
			setup: func(s *Service) {
				s.RegisterPublisher(newTestPublisher())
				_ = s.PublishSet(newTestSet("s1", "pub-1",
					model.Primitive{ID: "btn", Version: "1.0.0", Name: "Btn"},
				))
			},
			id:      "btn",
			version: "99.0.0",
			wantOK:  false,
		},
		{
			name:    "returns false for unknown id",
			setup:   func(s *Service) {},
			id:      "unknown",
			version: "1.0.0",
			wantOK:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService()
			tc.setup(svc)

			p, ok := svc.GetPrimitiveVersion(tc.id, tc.version)
			assert.Equal(t, tc.wantOK, ok)
			if tc.wantOK {
				require.NotNil(t, p)
				assert.Equal(t, tc.id, p.ID)
				assert.Equal(t, tc.version, p.Version)
			}
		})
	}
}

func TestListPrimitives(t *testing.T) {
	svc := NewService()
	assert.Empty(t, svc.ListPrimitives())

	svc.RegisterPublisher(newTestPublisher())
	_ = svc.PublishSet(newTestSet("s1", "pub-1",
		model.Primitive{ID: "a", Version: "1.0.0"},
		model.Primitive{ID: "b", Version: "1.0.0"},
	))

	prims := svc.ListPrimitives()
	assert.Len(t, prims, 2)
}

func TestListSets(t *testing.T) {
	svc := NewService()
	assert.Empty(t, svc.ListSets())

	svc.RegisterPublisher(newTestPublisher())
	_ = svc.PublishSet(newTestSet("s1", "pub-1"))
	_ = svc.PublishSet(newTestSet("s2", "pub-1"))

	sets := svc.ListSets()
	assert.Len(t, sets, 2)
}

func TestGetSet(t *testing.T) {
	svc := NewService()

	_, ok := svc.GetSet("missing")
	assert.False(t, ok)

	svc.RegisterPublisher(newTestPublisher())
	_ = svc.PublishSet(newTestSet("s1", "pub-1"))

	set, ok := svc.GetSet("s1")
	require.True(t, ok)
	assert.Equal(t, "s1", set.ID)
}

func TestConcurrentAccess(t *testing.T) {
	svc := NewService()
	svc.RegisterPublisher(newTestPublisher())

	var wg sync.WaitGroup
	const goroutines = 50

	// Concurrent writes
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			set := newTestSet("concurrent-set", "pub-1", model.Primitive{
				ID:      "prim",
				Version: "1.0.0",
				Name:    "Concurrent",
			})
			_ = svc.PublishSet(set)
		}(i)
	}

	// Concurrent reads
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc.GetPrimitive("prim")
			svc.GetPrimitiveVersion("prim", "1.0.0")
			svc.ListPrimitives()
			svc.ListSets()
			svc.GetSet("concurrent-set")
		}()
	}

	wg.Wait()

	// Verify final state is consistent
	p, ok := svc.GetPrimitive("prim")
	require.True(t, ok)
	assert.Equal(t, "prim", p.ID)
}
