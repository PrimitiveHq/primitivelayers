package storage

import (
	"fmt"
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryRegistryStore(t *testing.T) {
	store := NewMemoryRegistryStore()

	org := &Organization{ID: "test-org", Name: "Test Org"}
	require.NoError(t, store.CreateOrg(org))

	// Duplicate org should fail
	assert.Error(t, store.CreateOrg(org))

	got, err := store.GetOrg("test-org")
	require.NoError(t, err)
	assert.Equal(t, "Test Org", got.Name)

	// Set and authenticate API key
	require.NoError(t, store.SetAPIKey("key-123", "test-org"))
	orgID, err := store.AuthenticateKey("key-123")
	require.NoError(t, err)
	assert.Equal(t, "test-org", orgID)

	_, err = store.AuthenticateKey("bad-key")
	assert.Error(t, err)

	// Publish
	prims := []*primitives.Primitive{
		{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}},
	}
	resp, err := store.Publish("test-org", prims)
	require.NoError(t, err)
	assert.Equal(t, 1, resp.Published)

	// Get
	pub, err := store.Get("test-org", "btn")
	require.NoError(t, err)
	assert.Equal(t, "btn", pub.Primitive.ID)

	// Search
	searchResp, err := store.Search(SearchRequest{Query: "btn"})
	require.NoError(t, err)
	assert.Equal(t, 1, searchResp.Total)

	// ListByOrg
	list, err := store.ListByOrg("test-org")
	require.NoError(t, err)
	assert.Len(t, list, 1)
}

func TestMemorySnapshotStore(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{MaxSnapshots: 10})

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}

	snap, err := store.Save("comp1", tree, "user", "initial")
	require.NoError(t, err)
	assert.Equal(t, 1, snap.Version)

	// Save same content should return same snapshot
	snap2, err := store.Save("comp1", tree, "user", "same")
	require.NoError(t, err)
	assert.Equal(t, 1, snap2.Version)

	// Save different content
	tree2 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "grid"},
	}
	snap3, err := store.Save("comp1", tree2, "user", "changed")
	require.NoError(t, err)
	assert.Equal(t, 2, snap3.Version)

	// Get
	got, err := store.Get("comp1", 1)
	require.NoError(t, err)
	assert.Equal(t, "layout", got.Composition.Root.Primitive)

	// Latest
	latest, err := store.Latest("comp1")
	require.NoError(t, err)
	assert.Equal(t, 2, latest.Version)

	// List
	list, err := store.List("comp1")
	require.NoError(t, err)
	assert.Len(t, list, 2)

	// Diff
	diff, err := store.Diff("comp1", 1, 2)
	require.NoError(t, err)
	assert.True(t, diff.RootChanged)

	// Restore
	restored, err := store.Restore("comp1", 1)
	require.NoError(t, err)
	assert.Equal(t, "layout", restored.Root.Primitive)

	// ListCompositions
	ids, err := store.ListCompositions()
	require.NoError(t, err)
	assert.Contains(t, ids, "comp1")
}

func TestMemoryPolicyStore(t *testing.T) {
	store := NewMemoryPolicyStore()

	p := &Policy{ID: "pol1", Name: "Test Policy", Enabled: true}
	require.NoError(t, store.AddPolicy(p))

	// Missing ID/name
	assert.Error(t, store.AddPolicy(&Policy{}))

	got, found, err := store.GetPolicy("pol1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "Test Policy", got.Name)

	// Update
	p.Name = "Updated Policy"
	require.NoError(t, store.UpdatePolicy(p))

	// List
	list, err := store.ListPolicies()
	require.NoError(t, err)
	assert.Len(t, list, 1)

	// Audit
	entry := &AuditEntry{ID: "a1", Decision: "allowed", Violations: 0, PoliciesEval: 1}
	require.NoError(t, store.AddAuditEntry(entry))

	log, err := store.AuditLog(10)
	require.NoError(t, err)
	assert.Len(t, log, 1)

	// Remove
	require.NoError(t, store.RemovePolicy("pol1"))
	_, found, _ = store.GetPolicy("pol1")
	assert.False(t, found)
}

// --- Additional tests for applyRetention ---

func TestApplyRetention_MaxAgeOnly(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{MaxAge: 1 * time.Hour})

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}
	// Save first snapshot, then manually backdate it
	snap1, err := store.Save("comp1", tree, "user", "old")
	require.NoError(t, err)

	store.mu.Lock()
	store.snapshots["comp1"][0].CreatedAt = time.Now().Add(-2 * time.Hour)
	store.mu.Unlock()

	// Save new snapshot to trigger retention
	tree2 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "grid"},
	}
	_, err = store.Save("comp1", tree2, "user", "new")
	require.NoError(t, err)

	list, _ := store.List("comp1")
	assert.Equal(t, 1, len(list))
	// The old snapshot should be trimmed
	_ = snap1
}

func TestApplyRetention_MaxSnapshotsOnly(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{MaxSnapshots: 2})

	for i := 0; i < 5; i++ {
		tree := compose.CompositionTree{
			Root: compose.PrimitiveInstance{
				Primitive: fmt.Sprintf("prim-%d", i),
			},
		}
		_, err := store.Save("comp1", tree, "user", fmt.Sprintf("v%d", i))
		require.NoError(t, err)
	}

	list, _ := store.List("comp1")
	assert.Equal(t, 2, len(list))
}

func TestApplyRetention_BothMaxAgeAndMaxSnapshots(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{MaxAge: 1 * time.Hour, MaxSnapshots: 3})

	for i := 0; i < 5; i++ {
		tree := compose.CompositionTree{
			Root: compose.PrimitiveInstance{
				Primitive: fmt.Sprintf("prim-%d", i),
			},
		}
		_, err := store.Save("comp1", tree, "user", fmt.Sprintf("v%d", i))
		require.NoError(t, err)
	}

	list, _ := store.List("comp1")
	assert.LessOrEqual(t, len(list), 3)
}

func TestApplyRetention_NeitherSet(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{})

	for i := 0; i < 5; i++ {
		tree := compose.CompositionTree{
			Root: compose.PrimitiveInstance{
				Primitive: fmt.Sprintf("prim-%d", i),
			},
		}
		_, err := store.Save("comp1", tree, "user", fmt.Sprintf("v%d", i))
		require.NoError(t, err)
	}

	list, _ := store.List("comp1")
	assert.Equal(t, 5, len(list))
}

func TestApplyRetention_AllExpired(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{MaxAge: 1 * time.Second})

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "old"},
	}
	_, err := store.Save("comp1", tree, "user", "old")
	require.NoError(t, err)

	// Backdate all snapshots
	store.mu.Lock()
	for _, snap := range store.snapshots["comp1"] {
		snap.CreatedAt = time.Now().Add(-1 * time.Hour)
	}
	store.mu.Unlock()

	// Save new one to trigger retention
	tree2 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "new"},
	}
	_, err = store.Save("comp1", tree2, "user", "new")
	require.NoError(t, err)

	list, _ := store.List("comp1")
	assert.Equal(t, 1, len(list))
}

// --- Additional tests for Diff ---

func TestDiff_RootChanged(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{})

	tree1 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout-a"},
	}
	tree2 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout-b"},
	}

	store.Save("comp", tree1, "user", "v1")
	store.Save("comp", tree2, "user", "v2")

	diff, err := store.Diff("comp", 1, 2)
	require.NoError(t, err)
	assert.True(t, diff.RootChanged)
	assert.Equal(t, 1, diff.FromVersion)
	assert.Equal(t, 2, diff.ToVersion)
}

func TestDiff_ChildAddedRemoved(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{})

	tree1 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Children: []compose.ChildAssignment{
				{Primitive: "card-a"},
			},
		},
	}
	tree2 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Children: []compose.ChildAssignment{
				{Primitive: "card-b"},
			},
		},
	}

	store.Save("comp", tree1, "user", "v1")
	store.Save("comp", tree2, "user", "v2")

	diff, err := store.Diff("comp", 1, 2)
	require.NoError(t, err)

	hasAdded := false
	hasRemoved := false
	for _, c := range diff.Changes {
		if c.Type == "added" {
			hasAdded = true
		}
		if c.Type == "removed" {
			hasRemoved = true
		}
	}
	assert.True(t, hasAdded)
	assert.True(t, hasRemoved)
}

func TestDiff_ConfigOnlyChange(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{})

	tree1 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "card",
			Config:    map[string]interface{}{"title": "old"},
		},
	}
	tree2 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "card",
			Config:    map[string]interface{}{"title": "new"},
		},
	}

	store.Save("comp", tree1, "user", "v1")
	store.Save("comp", tree2, "user", "v2")

	diff, err := store.Diff("comp", 1, 2)
	require.NoError(t, err)
	assert.False(t, diff.RootChanged)
	assert.True(t, len(diff.Changes) > 0)
}

func TestDiff_IdenticalSnapshots(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{})

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "card", Config: map[string]interface{}{"a": "b"}},
	}

	store.Save("comp", tree, "user", "v1")
	// Different tree to get v2
	tree2 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "card2"},
	}
	store.Save("comp", tree2, "user", "v2")
	// Overwrite v3 with same as v2 won't create new version (dedup)

	diff, err := store.Diff("comp", 1, 1)
	require.NoError(t, err)
	assert.Empty(t, diff.Changes)
}

func TestDiff_NonExistentVersion(t *testing.T) {
	store := NewMemorySnapshotStore(RetentionPolicy{})

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "card"},
	}
	store.Save("comp", tree, "user", "v1")

	_, err := store.Diff("comp", 1, 99)
	assert.Error(t, err)
}

// --- Additional tests for collectChildPrimitivesRecursive ---

func TestCollectChildPrimitivesRecursive_DeeplyNested(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "root",
			Children: []compose.ChildAssignment{
				{
					Primitive: "level1",
					Children: []compose.ChildAssignment{
						{
							Primitive: "level2",
							Children: []compose.ChildAssignment{
								{Primitive: "level3"},
							},
						},
					},
				},
			},
		},
	}

	result := collectChildPrimitives(tree)
	assert.True(t, result["level1"])
	assert.True(t, result["level2"])
	assert.True(t, result["level3"])
	assert.False(t, result["root"])
}

func TestCollectChildPrimitivesRecursive_Empty(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "root"},
	}

	result := collectChildPrimitives(tree)
	assert.Empty(t, result)
}

func TestCollectChildPrimitivesRecursive_Deduplication(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "root",
			Children: []compose.ChildAssignment{
				{Primitive: "card"},
				{Primitive: "card"},
				{Primitive: "card"},
			},
		},
	}

	result := collectChildPrimitives(tree)
	assert.True(t, result["card"])
	assert.Equal(t, 1, len(result))
}

// --- Additional tests for ListOrgs ---

func TestListOrgs_Empty(t *testing.T) {
	store := NewMemoryRegistryStore()
	orgs, err := store.ListOrgs()
	require.NoError(t, err)
	assert.Empty(t, orgs)
}

func TestListOrgs_MultipleOrgs(t *testing.T) {
	store := NewMemoryRegistryStore()
	require.NoError(t, store.CreateOrg(&Organization{ID: "org-a", Name: "Org A"}))
	require.NoError(t, store.CreateOrg(&Organization{ID: "org-b", Name: "Org B"}))
	require.NoError(t, store.CreateOrg(&Organization{ID: "org-c", Name: "Org C"}))

	orgs, err := store.ListOrgs()
	require.NoError(t, err)
	assert.Len(t, orgs, 3)
}
