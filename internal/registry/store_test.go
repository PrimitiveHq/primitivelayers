package registry

import (
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAndGetOrg(t *testing.T) {
	store := NewStore()
	err := store.CreateOrg(&Organization{ID: "acme", Name: "Acme Corp"})
	require.NoError(t, err)

	org, err := store.GetOrg("acme")
	require.NoError(t, err)
	assert.Equal(t, "Acme Corp", org.Name)
	assert.False(t, org.CreatedAt.IsZero())
}

func TestCreateDuplicateOrg(t *testing.T) {
	store := NewStore()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	err := store.CreateOrg(&Organization{ID: "acme", Name: "Acme2"})
	assert.Equal(t, ErrOrgExists, err)
}

func TestPublishAndGet(t *testing.T) {
	store := NewStore()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	resp, err := store.Publish("acme", []*primitives.Primitive{
		{
			ID:      "metric-card",
			Version: "1.0.0",
			Kind:    primitives.KindUI,
			Intent:  primitives.Intent{Primary: "display", Description: "Shows metrics"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, resp.Published)

	pub, err := store.Get("acme", "metric-card")
	require.NoError(t, err)
	assert.Equal(t, "metric-card", pub.Primitive.ID)
}

func TestPublishInvalidPrimitive(t *testing.T) {
	store := NewStore()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})

	resp, err := store.Publish("acme", []*primitives.Primitive{
		{ID: "", Version: "", Kind: "ui"},
	})
	require.NoError(t, err)
	assert.Equal(t, 0, resp.Published)
	assert.NotEmpty(t, resp.Errors)
}

func TestPublishToNonexistentOrg(t *testing.T) {
	store := NewStore()
	_, err := store.Publish("nonexistent", []*primitives.Primitive{})
	assert.Equal(t, ErrOrgNotFound, err)
}

func TestSearch(t *testing.T) {
	store := NewStore()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.Publish("acme", []*primitives.Primitive{
		{ID: "metric-card", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "display", Description: "Shows metrics"}},
		{ID: "layout-grid", Version: "1.0.0", Kind: primitives.KindLayout, Intent: primitives.Intent{Primary: "arrange", Description: "Grid layout"}},
	})

	// Search by query
	resp := store.Search(SearchRequest{Query: "metric"})
	assert.Equal(t, 1, resp.Total)
	assert.Equal(t, "metric-card", resp.Results[0].Primitive.ID)

	// Search by kind
	resp = store.Search(SearchRequest{Kind: "layout"})
	assert.Equal(t, 1, resp.Total)
	assert.Equal(t, "layout-grid", resp.Results[0].Primitive.ID)

	// Search all
	resp = store.Search(SearchRequest{})
	assert.Equal(t, 2, resp.Total)
}

func TestSearchByOrg(t *testing.T) {
	store := NewStore()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.CreateOrg(&Organization{ID: "beta", Name: "Beta"})
	store.Publish("acme", []*primitives.Primitive{
		{ID: "widget-a", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "display"}},
	})
	store.Publish("beta", []*primitives.Primitive{
		{ID: "widget-b", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "display"}},
	})

	resp := store.Search(SearchRequest{OrgID: "acme"})
	assert.Equal(t, 1, resp.Total)
	assert.Equal(t, "widget-a", resp.Results[0].Primitive.ID)
}

func TestAPIKeyAuth(t *testing.T) {
	store := NewStore()
	store.CreateOrg(&Organization{ID: "acme", Name: "Acme"})
	store.SetAPIKey("test-key-123", "acme")

	orgID, err := store.AuthenticateKey("test-key-123")
	require.NoError(t, err)
	assert.Equal(t, "acme", orgID)

	_, err = store.AuthenticateKey("invalid-key")
	assert.Equal(t, ErrUnauthorized, err)
}

func TestGetNotFound(t *testing.T) {
	store := NewStore()
	_, err := store.Get("acme", "nonexistent")
	assert.Equal(t, ErrNotFound, err)
}
