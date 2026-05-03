package storage

import (
	"testing"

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
