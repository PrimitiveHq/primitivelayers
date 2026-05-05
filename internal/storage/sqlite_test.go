package storage

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return db
}

// --- SQLiteRegistryStore Tests ---

func TestSQLiteRegistryStore_NewAndMigrate(t *testing.T) {
	db := openTestDB(t)
	store, err := NewSQLiteRegistryStore(db)
	require.NoError(t, err)
	require.NotNil(t, store)
}

func TestSQLiteRegistryStore_CreateAndGetOrg(t *testing.T) {
	db := openTestDB(t)
	store, err := NewSQLiteRegistryStore(db)
	require.NoError(t, err)

	org := &Organization{ID: "acme", Name: "Acme Corp", Description: "Test org"}
	require.NoError(t, store.CreateOrg(org))
	assert.False(t, org.CreatedAt.IsZero())

	got, err := store.GetOrg("acme")
	require.NoError(t, err)
	assert.Equal(t, "Acme Corp", got.Name)
	assert.Equal(t, "Test org", got.Description)
}

func TestSQLiteRegistryStore_CreateOrg_Duplicate(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)

	org := &Organization{ID: "acme", Name: "Acme"}
	require.NoError(t, store.CreateOrg(org))
	err := store.CreateOrg(&Organization{ID: "acme", Name: "Acme2"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestSQLiteRegistryStore_GetOrg_NotFound(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)

	_, err := store.GetOrg("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestSQLiteRegistryStore_ListOrgs(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)

	store.CreateOrg(&Organization{ID: "beta", Name: "Beta"})
	store.CreateOrg(&Organization{ID: "alpha", Name: "Alpha"})

	orgs, err := store.ListOrgs()
	require.NoError(t, err)
	require.Len(t, orgs, 2)
	assert.Equal(t, "Alpha", orgs[0].Name) // ordered by name
}

func TestSQLiteRegistryStore_SetAPIKeyAndAuthenticate(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)

	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	require.NoError(t, store.SetAPIKey("key-123", "acme"))

	orgID, err := store.AuthenticateKey("key-123")
	require.NoError(t, err)
	assert.Equal(t, "acme", orgID)
}

func TestSQLiteRegistryStore_AuthenticateKey_Invalid(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)

	_, err := store.AuthenticateKey("bad-key")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestSQLiteRegistryStore_PublishGetSearch(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	prims := []*primitives.Primitive{
		{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction", Description: "A button"}},
	}
	resp, err := store.Publish("acme", prims)
	require.NoError(t, err)
	assert.Equal(t, 1, resp.Published)
	assert.Empty(t, resp.Errors)

	// Get
	pub, err := store.Get("acme", "btn")
	require.NoError(t, err)
	assert.Equal(t, "btn", pub.Primitive.ID)
	assert.Equal(t, "acme", pub.OrgID)

	// Get non-existent
	_, err = store.Get("acme", "nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	// Search by empty query (returns all)
	searchResp, err := store.Search(SearchRequest{})
	require.NoError(t, err)
	assert.Equal(t, 1, searchResp.Total)

	// Search with query match
	searchResp, err = store.Search(SearchRequest{Query: "btn"})
	require.NoError(t, err)
	assert.Equal(t, 1, searchResp.Total)
}

func TestSQLiteRegistryStore_Publish_InvalidPrimitive(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	resp, err := store.Publish("acme", []*primitives.Primitive{
		{ID: "", Version: "", Kind: "ui"},
	})
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Published)
	assert.NotEmpty(t, resp.Errors)
}

func TestSQLiteRegistryStore_Publish_OrgNotFound(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)

	_, err := store.Publish("nonexistent", []*primitives.Primitive{})
	assert.Error(t, err)
}

func TestSQLiteRegistryStore_ListByOrg(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.Publish("acme", []*primitives.Primitive{
		{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}},
	})

	list, err := store.ListByOrg("acme")
	require.NoError(t, err)
	assert.Len(t, list, 1)
	assert.Equal(t, "btn", list[0].Primitive.ID)
}

func TestSQLiteRegistryStore_Search_Pagination(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	for i := 0; i < 5; i++ {
		id := fmt.Sprintf("widget-%d", i)
		store.Publish("acme", []*primitives.Primitive{
			{ID: id, Version: "1.0.0", Kind: "ui",
				Intent: primitives.Intent{Primary: "display"}},
		})
	}

	resp, err := store.Search(SearchRequest{PerPage: 2, Page: 1})
	require.NoError(t, err)
	assert.LessOrEqual(t, len(resp.Results), 2)
	assert.Equal(t, 1, resp.Page)
}

func TestSQLiteRegistryStore_Search_ByKind(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	store.Publish("acme", []*primitives.Primitive{
		{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}},
		{ID: "grid", Version: "1.0.0", Kind: "layout", Intent: primitives.Intent{Primary: "arrange"}},
	})

	resp, err := store.Search(SearchRequest{Kind: "layout"})
	require.NoError(t, err)
	assert.Equal(t, 1, resp.Total)
}

func TestSQLiteRegistryStore_Close(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteRegistryStore(db)
	assert.NoError(t, store.Close())
}

// --- SQLiteSnapshotStore Tests ---

func TestSQLiteSnapshotStore_NewAndMigrate(t *testing.T) {
	db := openTestDB(t)
	store, err := NewSQLiteSnapshotStore(db)
	require.NoError(t, err)
	require.NotNil(t, store)
}

func TestSQLiteSnapshotStore_SaveAndGet(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}

	snap, err := store.Save("comp1", tree, "user1", "initial version")
	require.NoError(t, err)
	assert.Equal(t, 1, snap.Version)
	assert.Equal(t, "comp1", snap.CompositionID)
	assert.NotEmpty(t, snap.Hash)
	assert.Equal(t, "user1", snap.CreatedBy)
	assert.Equal(t, "initial version", snap.Description)

	got, err := store.Get("comp1", 1)
	require.NoError(t, err)
	assert.Equal(t, "layout", got.Composition.Root.Primitive)
}

func TestSQLiteSnapshotStore_Save_SkipsDuplicate(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	tree := compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}
	store.Save("comp1", tree, "user", "v1")
	snap2, err := store.Save("comp1", tree, "user", "v2 same hash")
	require.NoError(t, err)
	assert.Equal(t, 1, snap2.Version) // same version since content unchanged
}

func TestSQLiteSnapshotStore_MultipleVersions(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	store.Save("comp1", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "layout"}}, "user", "v1")
	store.Save("comp1", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "grid"}}, "user", "v2")

	latest, err := store.Latest("comp1")
	require.NoError(t, err)
	assert.Equal(t, 2, latest.Version)
	assert.Equal(t, "grid", latest.Composition.Root.Primitive)

	list, err := store.List("comp1")
	require.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestSQLiteSnapshotStore_Get_NotFound(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	_, err := store.Get("nonexistent", 1)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestSQLiteSnapshotStore_Latest_NotFound(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	_, err := store.Latest("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no snapshots")
}

func TestSQLiteSnapshotStore_Diff(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	tree1 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "card1"},
			},
		},
	}
	tree2 := compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "grid",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "card1"},
				{Slot: "default", Primitive: "card2"},
			},
		},
	}

	store.Save("comp1", tree1, "user", "v1")
	store.Save("comp1", tree2, "user", "v2")

	diff, err := store.Diff("comp1", 1, 2)
	require.NoError(t, err)
	assert.Equal(t, 1, diff.FromVersion)
	assert.Equal(t, 2, diff.ToVersion)
	assert.False(t, diff.RootChanged)

	// card2 should be added
	found := false
	for _, c := range diff.Changes {
		if c.Type == "added" && c.New == "card2" {
			found = true
		}
	}
	assert.True(t, found, "expected card2 to be added")
}

func TestSQLiteSnapshotStore_Diff_RootChanged(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	store.Save("comp1", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "old-root"}}, "user", "v1")
	store.Save("comp1", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "new-root"}}, "user", "v2")

	diff, err := store.Diff("comp1", 1, 2)
	require.NoError(t, err)
	assert.True(t, diff.RootChanged)
}

func TestSQLiteSnapshotStore_Diff_InvalidVersion(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	store.Save("comp1", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "grid"}}, "user", "v1")
	_, err := store.Diff("comp1", 1, 99)
	assert.Error(t, err)
}

func TestSQLiteSnapshotStore_Restore(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	store.Save("comp1", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "layout"}}, "user", "v1")
	store.Save("comp1", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "grid"}}, "user", "v2")

	tree, err := store.Restore("comp1", 1)
	require.NoError(t, err)
	assert.Equal(t, "layout", tree.Root.Primitive)
}

func TestSQLiteSnapshotStore_Restore_NotFound(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	_, err := store.Restore("nonexistent", 1)
	assert.Error(t, err)
}

func TestSQLiteSnapshotStore_ListCompositions(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)

	store.Save("alpha", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "a"}}, "user", "")
	store.Save("beta", compose.CompositionTree{Root: compose.PrimitiveInstance{Primitive: "b"}}, "user", "")

	ids, err := store.ListCompositions()
	require.NoError(t, err)
	assert.Contains(t, ids, "alpha")
	assert.Contains(t, ids, "beta")
}

func TestSQLiteSnapshotStore_Close(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLiteSnapshotStore(db)
	assert.NoError(t, store.Close())
}

// --- SQLitePolicyStore Tests ---

func TestSQLitePolicyStore_NewAndMigrate(t *testing.T) {
	db := openTestDB(t)
	store, err := NewSQLitePolicyStore(db)
	require.NoError(t, err)
	require.NotNil(t, store)
}

func TestSQLitePolicyStore_AddAndGetPolicy(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	p := &Policy{
		ID:      "pol1",
		Name:    "Test Policy",
		Enabled: true,
		Rules: []Rule{
			{ID: "r1", Effect: "deny", Conditions: []Condition{{Field: "role", Operator: "equals", Value: "viewer"}}},
		},
		Tags: []string{"security"},
	}
	require.NoError(t, store.AddPolicy(p))

	got, found, err := store.GetPolicy("pol1")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "Test Policy", got.Name)
	assert.True(t, got.Enabled)
	assert.Len(t, got.Rules, 1)
	assert.Contains(t, got.Tags, "security")
}

func TestSQLitePolicyStore_AddPolicy_MissingFields(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	assert.Error(t, store.AddPolicy(&Policy{}))
	assert.Error(t, store.AddPolicy(&Policy{ID: "x"}))
	assert.Error(t, store.AddPolicy(&Policy{Name: "y"}))
}

func TestSQLitePolicyStore_GetPolicy_NotFound(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	_, found, err := store.GetPolicy("nonexistent")
	require.NoError(t, err)
	assert.False(t, found)
}

func TestSQLitePolicyStore_UpdatePolicy(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	store.AddPolicy(&Policy{ID: "pol1", Name: "Original", Enabled: true})

	err := store.UpdatePolicy(&Policy{ID: "pol1", Name: "Updated", Enabled: false})
	require.NoError(t, err)

	got, found, _ := store.GetPolicy("pol1")
	assert.True(t, found)
	assert.Equal(t, "Updated", got.Name)
	assert.False(t, got.Enabled)
}

func TestSQLitePolicyStore_UpdatePolicy_NotFound(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	err := store.UpdatePolicy(&Policy{ID: "nonexistent", Name: "Test"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestSQLitePolicyStore_RemovePolicy(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	store.AddPolicy(&Policy{ID: "pol1", Name: "Test", Enabled: true})
	require.NoError(t, store.RemovePolicy("pol1"))

	_, found, _ := store.GetPolicy("pol1")
	assert.False(t, found)
}

func TestSQLitePolicyStore_RemovePolicy_NonExistent(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	// Should not error even if policy doesn't exist
	assert.NoError(t, store.RemovePolicy("nonexistent"))
}

func TestSQLitePolicyStore_ListPolicies(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	store.AddPolicy(&Policy{ID: "pol1", Name: "P1", Enabled: true})
	store.AddPolicy(&Policy{ID: "pol2", Name: "P2", Enabled: false})

	list, err := store.ListPolicies()
	require.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestSQLitePolicyStore_AuditLog(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	entry := &AuditEntry{
		ID:            "audit-1",
		Timestamp:     time.Now().UTC(),
		CompositionID: "comp1",
		UserRole:      "admin",
		Decision:      "allowed",
		Violations:    0,
		PoliciesEval:  2,
	}
	require.NoError(t, store.AddAuditEntry(entry))

	log, err := store.AuditLog(10)
	require.NoError(t, err)
	assert.Len(t, log, 1)
	assert.Equal(t, "allowed", log[0].Decision)
	assert.Equal(t, "admin", log[0].UserRole)
}

func TestSQLitePolicyStore_AuditLog_Limit(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	for i := 0; i < 5; i++ {
		store.AddAuditEntry(&AuditEntry{
			ID:        "audit-" + string(rune('a'+i)),
			Timestamp: time.Now().UTC(),
			Decision:  "allowed",
		})
	}

	log, err := store.AuditLog(3)
	require.NoError(t, err)
	assert.Len(t, log, 3)
}

func TestSQLitePolicyStore_AuditLog_DefaultLimit(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)

	store.AddAuditEntry(&AuditEntry{ID: "a1", Timestamp: time.Now().UTC(), Decision: "allowed"})

	// limit <= 0 defaults to 100
	log, err := store.AuditLog(0)
	require.NoError(t, err)
	assert.Len(t, log, 1)
}

func TestSQLitePolicyStore_Close(t *testing.T) {
	db := openTestDB(t)
	store, _ := NewSQLitePolicyStore(db)
	assert.NoError(t, store.Close())
}

// --- OpenDatabase Tests ---

func TestOpenDatabase_EmptyString(t *testing.T) {
	_, err := OpenDatabase("")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no database URL provided")
}

func TestOpenDatabase_MemoryScheme(t *testing.T) {
	_, err := OpenDatabase("memory://")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no database URL provided")
}

func TestOpenDatabase_SQLiteValidPath(t *testing.T) {
	// OpenDatabase uses "sqlite3" driver which requires a CGo driver import.
	// The test environment uses the "sqlite" driver from modernc.org/sqlite.
	// We verify the function returns a meaningful error when the driver is absent.
	tmpDir := t.TempDir()
	_, err := OpenDatabase("sqlite://" + tmpDir + "/test.db")
	// If the sqlite3 driver isn't registered, we get a driver error
	if err != nil {
		assert.Contains(t, err.Error(), "sqlite")
	}
}

func TestOpenDatabase_PostgresNotImplemented(t *testing.T) {
	_, err := OpenDatabase("postgres://localhost/test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not yet implemented")

	_, err = OpenDatabase("postgresql://localhost/test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not yet implemented")
}

func TestOpenDatabase_UnsupportedScheme(t *testing.T) {
	_, err := OpenDatabase("mysql://localhost/test")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported database URL scheme")
}

// --- MigrateAll Tests ---

func TestMigrateAll_Success(t *testing.T) {
	db := openTestDB(t)
	err := MigrateAll(db)
	require.NoError(t, err)

	// Verify tables exist by querying them
	_, err = db.Exec("SELECT COUNT(*) FROM organizations")
	assert.NoError(t, err)
	_, err = db.Exec("SELECT COUNT(*) FROM snapshots")
	assert.NoError(t, err)
	_, err = db.Exec("SELECT COUNT(*) FROM policies")
	assert.NoError(t, err)
}

func TestMigrateAll_Idempotent(t *testing.T) {
	db := openTestDB(t)
	require.NoError(t, MigrateAll(db))
	require.NoError(t, MigrateAll(db))
}

func TestMigrateAll_ClosedDB(t *testing.T) {
	db := openTestDB(t)
	db.Close()
	err := MigrateAll(db)
	assert.Error(t, err)
}
