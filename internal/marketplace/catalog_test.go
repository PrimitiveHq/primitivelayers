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
