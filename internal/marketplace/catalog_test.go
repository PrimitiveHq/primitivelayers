package marketplace

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCatalog_PublishAndGet(t *testing.T) {
	c := NewCatalog()

	pkg := &Package{
		Name:      "buttons",
		Namespace: "acme",
		Version:   "1.0.0",
		Primitives: []*primitives.Primitive{
			{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}},
		},
		Visibility: VisibilityPublic,
		Tags:       []string{"ui", "buttons"},
	}
	require.NoError(t, c.Publish(pkg))

	got, err := c.Get("acme/buttons", "1.0.0")
	require.NoError(t, err)
	assert.Equal(t, "buttons", got.Name)
	assert.NotEmpty(t, got.Hash)

	// Duplicate version should fail
	assert.Error(t, c.Publish(pkg))

	// Missing fields
	assert.Error(t, c.Publish(&Package{}))
}

func TestCatalog_Search(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "buttons", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}}},
		Visibility: VisibilityPublic, Tags: []string{"ui"},
	})
	c.Publish(&Package{
		Name: "forms", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "form", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "data-entry"}}},
		Visibility: VisibilityPublic, Tags: []string{"forms"},
	})

	results := c.Search("button", nil, 10)
	assert.Len(t, results, 1)
	assert.Equal(t, "buttons", results[0].Package.Name)

	results = c.Search("", []string{"ui"}, 10)
	assert.Len(t, results, 1)

	results = c.Search("", nil, 10)
	assert.Len(t, results, 2)
}

func TestCatalog_Install(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "buttons", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}}},
		Visibility: VisibilityPublic,
	})

	prims, err := c.Install("acme/buttons", "1.0.0")
	require.NoError(t, err)
	assert.Len(t, prims, 1)

	// Check download count incremented
	pkg, _ := c.Get("acme/buttons", "1.0.0")
	assert.Equal(t, int64(1), pkg.Downloads)
}

func TestCatalog_ListVersions(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "buttons", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}}},
		Visibility: VisibilityPublic,
	})
	c.Publish(&Package{
		Name: "buttons", Namespace: "acme", Version: "1.1.0",
		Primitives: []*primitives.Primitive{{ID: "btn", Version: "1.1.0", Kind: "ui", Intent: primitives.Intent{Primary: "interaction"}}},
		Visibility: VisibilityPublic,
	})

	versions := c.ListVersions("acme/buttons")
	assert.Len(t, versions, 2)
}

func TestCatalog_ResolveDeps(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "base", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "base", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "base"}}},
		Visibility: VisibilityPublic,
	})
	c.Publish(&Package{
		Name: "forms", Namespace: "acme", Version: "1.0.0",
		Primitives:   []*primitives.Primitive{{ID: "form", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "form"}}},
		Dependencies: []Dependency{{Name: "acme/base", Version: "1.0.0"}},
		Visibility:   VisibilityPublic,
	})

	lock, err := c.ResolveDependencies("acme/forms", "1.0.0")
	require.NoError(t, err)
	assert.Len(t, lock.Entries, 2)
}

func TestCatalog_Get_NonexistentPackage(t *testing.T) {
	c := NewCatalog()
	_, err := c.Get("no/such-pkg", "1.0.0")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "package not found")
}

func TestCatalog_Get_InvalidVersion(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "buttons", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "click"}}},
		Visibility: VisibilityPublic,
	})

	_, err := c.Get("acme/buttons", "9.9.9")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "version 9.9.9 not found")
}

func TestCatalog_Get_LatestVersion(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "buttons", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "btn", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "click"}}},
		Visibility: VisibilityPublic,
	})
	c.Publish(&Package{
		Name: "buttons", Namespace: "acme", Version: "2.0.0",
		Primitives: []*primitives.Primitive{{ID: "btn", Version: "2.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "click"}}},
		Visibility: VisibilityPublic,
	})

	pkg, err := c.Get("acme/buttons", "latest")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", pkg.Version)

	pkg2, err := c.Get("acme/buttons", "")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", pkg2.Version)
}

func TestCatalog_Search_EmptyQuery(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "popular", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "pop", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "display"}}},
		Visibility: VisibilityPublic, Downloads: 500,
	})
	c.Publish(&Package{
		Name: "niche", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "nch", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "display"}}},
		Visibility: VisibilityPublic, Downloads: 100,
	})

	results := c.Search("", nil, 10)
	assert.Len(t, results, 2)
	// Higher downloads = higher score, should appear first
	assert.GreaterOrEqual(t, results[0].Score, results[1].Score)
}

func TestCatalog_Search_PrivatePackageExclusion(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "private-pkg", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "prv", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "internal"}}},
		Visibility: VisibilityPrivate,
	})

	results := c.Search("private", nil, 10)
	assert.Len(t, results, 0)
}

func TestCatalog_Search_TagFiltering(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "tagged", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "tg", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "display"}}},
		Visibility: VisibilityPublic, Tags: []string{"dashboard"},
	})
	c.Publish(&Package{
		Name: "untagged", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "ut", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "display"}}},
		Visibility: VisibilityPublic, Tags: []string{"forms"},
	})

	results := c.Search("", []string{"dashboard"}, 10)
	assert.Len(t, results, 1)
	assert.Equal(t, "tagged", results[0].Package.Name)
}

func TestCatalog_Install_DownloadCounterIncrement(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "widgets", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "w", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "display"}}},
		Visibility: VisibilityPublic,
	})

	c.Install("acme/widgets", "1.0.0")
	c.Install("acme/widgets", "1.0.0")
	c.Install("acme/widgets", "1.0.0")

	pkg, _ := c.Get("acme/widgets", "1.0.0")
	assert.Equal(t, int64(3), pkg.Downloads)
}

func TestCatalog_Install_MissingPackage(t *testing.T) {
	c := NewCatalog()
	_, err := c.Install("no/such-pkg", "1.0.0")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "package not found")
}

func TestCatalog_Install_MissingVersion(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "widgets", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "w", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "display"}}},
		Visibility: VisibilityPublic,
	})

	_, err := c.Install("acme/widgets", "9.9.9")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "version 9.9.9 not found")
}

func TestCatalog_Install_LatestVersion(t *testing.T) {
	c := NewCatalog()
	c.Publish(&Package{
		Name: "widgets", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{{ID: "w", Version: "1.0.0", Kind: "ui", Intent: primitives.Intent{Primary: "display"}}},
		Visibility: VisibilityPublic,
	})

	prims, err := c.Install("acme/widgets", "latest")
	require.NoError(t, err)
	assert.Len(t, prims, 1)
}

func TestCatalog_Publish_NoPrimitives(t *testing.T) {
	c := NewCatalog()
	err := c.Publish(&Package{
		Name: "empty", Namespace: "acme", Version: "1.0.0",
		Primitives: []*primitives.Primitive{},
		Visibility: VisibilityPublic,
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least one primitive")
}
