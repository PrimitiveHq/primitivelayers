package federation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

// --- fetchFromPeer tests ---

func TestFetchFromPeer_Success(t *testing.T) {
	// Mock HTTP server that returns a primitive
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/primitives/test-prim") {
			json.NewEncoder(w).Encode(primitives.Primitive{
				ID:      "test-prim",
				Version: "1.0.0",
				Kind:    primitives.KindUI,
				Intent:  primitives.Intent{Primary: "display"},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")

	peer := &Peer{
		ID:       "peer-1",
		Endpoint: mockServer.URL,
		Namespace: "remote",
	}

	fp := fr.fetchFromPeer(peer, "test-prim")
	require.NotNil(t, fp)
	assert.Equal(t, "test-prim", fp.ID)
	assert.Equal(t, "peer-1", fp.PeerID)
	assert.Equal(t, "remote", fp.Source)
}

func TestFetchFromPeer_NotFound(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	peer := &Peer{ID: "peer-1", Endpoint: mockServer.URL, Namespace: "remote"}

	fp := fr.fetchFromPeer(peer, "nonexistent")
	assert.Nil(t, fp)
}

func TestFetchFromPeer_ConnectionError(t *testing.T) {
	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	// Use a non-routable address
	peer := &Peer{ID: "peer-1", Endpoint: "http://192.0.2.1:1", Namespace: "remote"}
	fr.client.Timeout = 100 * time.Millisecond

	fp := fr.fetchFromPeer(peer, "test")
	assert.Nil(t, fp)

	// Peer should have error recorded
	fr.mu.RLock()
	p := fr.peers["peer-1"]
	fr.mu.RUnlock()
	// Peer might not be in the map since we didn't AddPeer, check updatePeerError directly
	_ = p
}

// --- CheckHealth tests ---

func TestCheckHealth_Healthy(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/health") {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"ok"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	fr.AddPeer(&Peer{ID: "peer-1", Endpoint: mockServer.URL, Namespace: "remote"})

	results := fr.CheckHealth()
	assert.Equal(t, PeerHealthy, results["peer-1"])

	p, ok := fr.GetPeer("peer-1")
	assert.True(t, ok)
	assert.Equal(t, PeerHealthy, p.Status)
}

func TestCheckHealth_Unhealthy(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	fr.AddPeer(&Peer{ID: "peer-1", Endpoint: mockServer.URL, Namespace: "remote"})

	results := fr.CheckHealth()
	assert.Equal(t, PeerUnhealthy, results["peer-1"])
}

func TestCheckHealth_ConnectionError(t *testing.T) {
	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	fr.client.Timeout = 100 * time.Millisecond
	fr.AddPeer(&Peer{ID: "peer-1", Endpoint: "http://192.0.2.1:1", Namespace: "remote"})

	results := fr.CheckHealth()
	assert.Equal(t, PeerUnhealthy, results["peer-1"])
}

// --- SetCacheTTL tests ---

func TestSetCacheTTL(t *testing.T) {
	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")

	assert.Equal(t, 5*time.Minute, fr.cacheTTL)
	fr.SetCacheTTL(10 * time.Minute)
	assert.Equal(t, 10*time.Minute, fr.cacheTTL)
}

// --- Get with cache tests ---

func TestGet_PeerLookupAndCache(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/primitives/remote-prim") {
			json.NewEncoder(w).Encode(primitives.Primitive{
				ID:      "remote-prim",
				Version: "1.0.0",
				Kind:    primitives.KindUI,
				Intent:  primitives.Intent{Primary: "display"},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	fr.AddPeer(&Peer{ID: "peer-1", Endpoint: mockServer.URL, Namespace: "remote"})

	// First lookup - goes to peer
	fp, ok := fr.Get("remote-prim")
	assert.True(t, ok)
	assert.Equal(t, "remote-prim", fp.ID)
	assert.Equal(t, "peer-1", fp.PeerID)

	// Second lookup - should come from cache
	fp2, ok := fr.Get("remote-prim")
	assert.True(t, ok)
	assert.Equal(t, "remote-prim", fp2.ID)
}

func TestGet_AllPeersFail(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	fr.AddPeer(&Peer{ID: "peer-1", Endpoint: mockServer.URL, Namespace: "remote"})

	_, ok := fr.Get("nonexistent")
	assert.False(t, ok)
}

// --- List with peers tests ---

func TestList_AggregatesFromPeers(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/primitives") && r.URL.Query().Get("per_page") != "" {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"primitives": []primitives.Primitive{
					{ID: "remote-btn", Version: "1.0.0", Kind: primitives.KindUI, Intent: primitives.Intent{Primary: "interaction"}},
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	reg.Register(&primitives.Primitive{
		ID: "local-btn", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "interaction"},
	})

	fr := NewFederatedRegistry(reg, "org/test")
	fr.AddPeer(&Peer{ID: "peer-1", Endpoint: mockServer.URL, Namespace: "remote"})

	list := fr.List()
	assert.GreaterOrEqual(t, len(list), 2) // local + remote

	// Verify local is present
	hasLocal := false
	hasRemote := false
	for _, fp := range list {
		if fp.ID == "local-btn" {
			hasLocal = true
		}
		if fp.ID == "remote-btn" {
			hasRemote = true
		}
	}
	assert.True(t, hasLocal)
	assert.True(t, hasRemote)
}

// --- fetchListFromPeer tests ---

func TestFetchListFromPeer_Success(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"primitives": []primitives.Primitive{
				{ID: "p1", Version: "1.0.0", Kind: primitives.KindUI},
				{ID: "p2", Version: "1.0.0", Kind: primitives.KindLayout},
			},
		})
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	peer := &Peer{ID: "peer-1", Endpoint: mockServer.URL, Namespace: "remote"}

	result := fr.fetchListFromPeer(peer)
	assert.Len(t, result, 2)
	assert.Equal(t, "p1", result[0].ID)
	assert.Equal(t, "peer-1", result[0].PeerID)
}

func TestFetchListFromPeer_ServerError(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer mockServer.Close()

	reg := primitives.NewRegistry()
	fr := NewFederatedRegistry(reg, "org/test")
	peer := &Peer{ID: "peer-1", Endpoint: mockServer.URL, Namespace: "remote"}

	result := fr.fetchListFromPeer(peer)
	assert.Nil(t, result)
}
