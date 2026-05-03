package snapshot

import (
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeTree(rootPrimitive string, children ...string) compose.CompositionTree {
	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: rootPrimitive,
			Config:    map[string]interface{}{"columns": 2},
		},
	}
	for _, c := range children {
		tree.Root.Children = append(tree.Root.Children, compose.ChildAssignment{
			Slot:      "default",
			Primitive: c,
		})
	}
	return tree
}

func TestSaveAndGet(t *testing.T) {
	store := NewStore(RetentionPolicy{})

	snap, err := store.Save("dashboard", makeTree("layout-grid", "metric-card"), "user1", "initial")
	require.NoError(t, err)
	assert.Equal(t, 1, snap.Version)
	assert.Equal(t, "dashboard", snap.CompositionID)
	assert.NotEmpty(t, snap.Hash)

	retrieved, err := store.Get("dashboard", 1)
	require.NoError(t, err)
	assert.Equal(t, snap.Hash, retrieved.Hash)
}

func TestMultipleVersions(t *testing.T) {
	store := NewStore(RetentionPolicy{})

	store.Save("dash", makeTree("grid", "card1"), "user1", "v1")
	store.Save("dash", makeTree("grid", "card1", "card2"), "user1", "v2")

	latest, err := store.Latest("dash")
	require.NoError(t, err)
	assert.Equal(t, 2, latest.Version)

	list := store.List("dash")
	assert.Len(t, list, 2)
	assert.Equal(t, 2, list[0].Version) // newest first
}

func TestSkipDuplicates(t *testing.T) {
	store := NewStore(RetentionPolicy{})

	tree := makeTree("grid", "card")
	store.Save("dash", tree, "user1", "v1")
	snap, _ := store.Save("dash", tree, "user1", "v2 same")

	// Should return the existing snapshot since hash is the same
	assert.Equal(t, 1, snap.Version)
}

func TestDiff(t *testing.T) {
	store := NewStore(RetentionPolicy{})

	store.Save("dash", makeTree("grid", "card1"), "user1", "v1")
	store.Save("dash", makeTree("grid", "card1", "card2"), "user1", "v2")

	diff, err := store.Diff("dash", 1, 2)
	require.NoError(t, err)
	assert.Equal(t, 1, diff.FromVersion)
	assert.Equal(t, 2, diff.ToVersion)
	assert.False(t, diff.RootChanged)

	// card2 was added
	found := false
	for _, c := range diff.Changes {
		if c.Type == "added" && c.New == "card2" {
			found = true
		}
	}
	assert.True(t, found, "expected card2 to be added")
}

func TestDiffRootChanged(t *testing.T) {
	store := NewStore(RetentionPolicy{})

	store.Save("dash", makeTree("grid-old"), "user1", "v1")
	store.Save("dash", makeTree("grid-new"), "user1", "v2")

	diff, err := store.Diff("dash", 1, 2)
	require.NoError(t, err)
	assert.True(t, diff.RootChanged)
}

func TestRestore(t *testing.T) {
	store := NewStore(RetentionPolicy{})

	store.Save("dash", makeTree("grid", "card1"), "user1", "v1")
	store.Save("dash", makeTree("grid", "card1", "card2"), "user1", "v2")

	tree, err := store.Restore("dash", 1)
	require.NoError(t, err)
	assert.Equal(t, "grid", tree.Root.Primitive)
	assert.Len(t, tree.Root.Children, 1)
}

func TestRetentionMaxSnapshots(t *testing.T) {
	store := NewStore(RetentionPolicy{MaxSnapshots: 2})

	store.Save("dash", makeTree("grid", "card1"), "user1", "v1")
	store.Save("dash", makeTree("grid", "card2"), "user1", "v2")
	store.Save("dash", makeTree("grid", "card3"), "user1", "v3")

	list := store.List("dash")
	assert.Len(t, list, 2)
	assert.Equal(t, 3, list[0].Version)
	assert.Equal(t, 2, list[1].Version)
}

func TestRetentionMaxAge(t *testing.T) {
	store := NewStore(RetentionPolicy{MaxAge: time.Millisecond})

	store.Save("dash", makeTree("grid", "old"), "user1", "old")
	time.Sleep(10 * time.Millisecond)
	store.Save("dash", makeTree("grid", "new"), "user1", "new")

	list := store.List("dash")
	assert.Equal(t, 1, len(list))
}

func TestListCompositions(t *testing.T) {
	store := NewStore(RetentionPolicy{})

	store.Save("alpha", makeTree("grid"), "user1", "")
	store.Save("beta", makeTree("grid"), "user1", "")

	ids := store.ListCompositions()
	assert.Contains(t, ids, "alpha")
	assert.Contains(t, ids, "beta")
}

func TestGetNotFound(t *testing.T) {
	store := NewStore(RetentionPolicy{})

	_, err := store.Get("nonexistent", 1)
	assert.Error(t, err)

	store.Save("dash", makeTree("grid"), "user1", "")
	_, err = store.Get("dash", 99)
	assert.Error(t, err)
}
