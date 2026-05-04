package federation

import (
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFederatedRegistry(t *testing.T) {
	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")

	assert.NotNil(t, fr)
	assert.Equal(t, "org/test", fr.namespace)
	assert.Empty(t, fr.ListPeers())
}

func TestAddAndRemovePeer(t *testing.T) {
	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")

	peer := &Peer{
		ID:       "peer-1",
		Name:     "Test Peer",
		Endpoint: "http://localhost:4201",
		Namespace: "org/remote",
	}

	err := fr.AddPeer(peer)
	require.NoError(t, err)

	peers := fr.ListPeers()
	assert.Len(t, peers, 1)
	assert.Equal(t, TrustReadOnly, peers[0].TrustLevel)

	p, ok := fr.GetPeer("peer-1")
	assert.True(t, ok)
	assert.Equal(t, "Test Peer", p.Name)

	err = fr.RemovePeer("peer-1")
	require.NoError(t, err)
	assert.Empty(t, fr.ListPeers())
}

func TestAddPeer_Validation(t *testing.T) {
	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")

	err := fr.AddPeer(&Peer{})
	assert.Error(t, err)

	err = fr.AddPeer(&Peer{ID: "p1", Endpoint: "http://x", TrustLevel: TrustBlocklist})
	assert.Error(t, err)
}

func TestRemovePeer_NotFound(t *testing.T) {
	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")

	err := fr.RemovePeer("nonexistent")
	assert.Error(t, err)
}

func TestGet_LocalFirst(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "local-prim",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "test"},
	})

	fr := NewFederatedRegistry(reg, "org/test")
	fp, ok := fr.Get("local-prim")
	assert.True(t, ok)
	assert.Equal(t, "local", fp.PeerID)
	assert.Equal(t, "org/test", fp.Source)
}

func TestList_IncludesLocal(t *testing.T) {
	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID:      "prim-1",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "test"},
	})

	fr := NewFederatedRegistry(reg, "org/test")
	list := fr.List()
	assert.Len(t, list, 1)
	assert.Equal(t, "prim-1", list[0].ID)
}

func TestCacheExpiry(t *testing.T) {
	entry := &CacheEntry{
		CachedAt: time.Now().Add(-10 * time.Minute),
		TTL:      5 * time.Minute,
	}
	assert.True(t, entry.IsExpired())

	entry2 := &CacheEntry{
		CachedAt: time.Now(),
		TTL:      5 * time.Minute,
	}
	assert.False(t, entry2.IsExpired())
}

func TestInvalidateCache(t *testing.T) {
	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")

	fr.mu.Lock()
	fr.cache["test"] = &CacheEntry{CachedAt: time.Now(), TTL: time.Hour}
	fr.mu.Unlock()

	fr.InvalidateCache()

	fr.mu.RLock()
	assert.Empty(t, fr.cache)
	fr.mu.RUnlock()
}
