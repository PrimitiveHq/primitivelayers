// Package federation implements a federated registry mesh that enables multiple
// PrimitiveLayers instances to discover primitives across organizational boundaries.
package federation

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// TrustLevel defines the level of trust for a federated peer.
type TrustLevel string

const (
	TrustFull      TrustLevel = "full"
	TrustReadOnly  TrustLevel = "readonly"
	TrustBlocklist TrustLevel = "blocklist"
)

// PeerStatus represents the health state of a federated peer.
type PeerStatus string

const (
	PeerHealthy      PeerStatus = "healthy"
	PeerUnhealthy    PeerStatus = "unhealthy"
	PeerUnknown      PeerStatus = "unknown"
	PeerDisconnected PeerStatus = "disconnected"
)

// Peer represents a remote PrimitiveLayers instance in the federation.
type Peer struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Endpoint     string     `json:"endpoint"`
	Namespace    string     `json:"namespace"`
	TrustLevel   TrustLevel `json:"trust_level"`
	Status       PeerStatus `json:"status"`
	LastSeen     time.Time  `json:"last_seen"`
	LastError    string     `json:"last_error,omitempty"`
	RegisteredAt time.Time  `json:"registered_at"`
}

// NamespacePolicy defines access rules for a namespace.
type NamespacePolicy struct {
	Namespace  string     `json:"namespace"`
	TrustLevel TrustLevel `json:"trust_level"`
	AllowRead  bool       `json:"allow_read"`
	AllowWrite bool       `json:"allow_write"`
}

// FederatedPrimitive wraps a primitive with source attribution.
type FederatedPrimitive struct {
	*primitives.Primitive
	Source   string    `json:"_source"`
	PeerID  string    `json:"_peer_id"`
	CachedAt time.Time `json:"_cached_at"`
}

// CacheEntry holds a cached primitive lookup result.
type CacheEntry struct {
	Primitives []*FederatedPrimitive
	CachedAt   time.Time
	TTL        time.Duration
}

// IsExpired returns true if the cache entry has exceeded its TTL.
func (c *CacheEntry) IsExpired() bool {
	return time.Since(c.CachedAt) > c.TTL
}

// FederatedRegistry wraps a local primitives.Registry with federated peer lookups.
type FederatedRegistry struct {
	mu        sync.RWMutex
	local     *primitives.Registry
	peers     map[string]*Peer
	cache     map[string]*CacheEntry
	cacheTTL  time.Duration
	client    *http.Client
	namespace string
}

// NewFederatedRegistry creates a new federated registry wrapping the local registry.
func NewFederatedRegistry(local *primitives.Registry, namespace string) *FederatedRegistry {
	return &FederatedRegistry{
		local:     local,
		peers:     make(map[string]*Peer),
		cache:     make(map[string]*CacheEntry),
		cacheTTL:  5 * time.Minute,
		namespace: namespace,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SetCacheTTL configures the TTL for cached federated lookups.
func (fr *FederatedRegistry) SetCacheTTL(ttl time.Duration) {
	fr.mu.Lock()
	defer fr.mu.Unlock()
	fr.cacheTTL = ttl
}

// AddPeer registers a remote peer in the federation.
func (fr *FederatedRegistry) AddPeer(peer *Peer) error {
	if peer.ID == "" || peer.Endpoint == "" {
		return fmt.Errorf("peer id and endpoint are required")
	}
	if peer.TrustLevel == "" {
		peer.TrustLevel = TrustReadOnly
	}
	if peer.TrustLevel == TrustBlocklist {
		return fmt.Errorf("cannot add a blocklisted peer")
	}

	fr.mu.Lock()
	defer fr.mu.Unlock()

	peer.RegisteredAt = time.Now().UTC()
	peer.Status = PeerUnknown
	fr.peers[peer.ID] = peer
	return nil
}

// RemovePeer removes a peer from the federation.
func (fr *FederatedRegistry) RemovePeer(id string) error {
	fr.mu.Lock()
	defer fr.mu.Unlock()

	if _, exists := fr.peers[id]; !exists {
		return fmt.Errorf("peer not found: %s", id)
	}
	delete(fr.peers, id)
	return nil
}

// GetPeer retrieves a peer by ID.
func (fr *FederatedRegistry) GetPeer(id string) (*Peer, bool) {
	fr.mu.RLock()
	defer fr.mu.RUnlock()
	p, ok := fr.peers[id]
	return p, ok
}

// ListPeers returns all registered peers.
func (fr *FederatedRegistry) ListPeers() []*Peer {
	fr.mu.RLock()
	defer fr.mu.RUnlock()

	result := make([]*Peer, 0, len(fr.peers))
	for _, p := range fr.peers {
		result = append(result, p)
	}
	return result
}

// Get looks up a primitive by ID, first in the local registry, then in federated peers.
func (fr *FederatedRegistry) Get(id string) (*FederatedPrimitive, bool) {
	if p, ok := fr.local.Get(id); ok {
		return &FederatedPrimitive{
			Primitive: p,
			Source:    fr.namespace,
			PeerID:   "local",
		}, true
	}

	fr.mu.RLock()
	cacheKey := "get:" + id
	if entry, ok := fr.cache[cacheKey]; ok && !entry.IsExpired() {
		fr.mu.RUnlock()
		if len(entry.Primitives) > 0 {
			return entry.Primitives[0], true
		}
		return nil, false
	}
	fr.mu.RUnlock()

	for _, peer := range fr.ListPeers() {
		if peer.TrustLevel == TrustBlocklist || peer.Status == PeerDisconnected {
			continue
		}

		fp := fr.fetchFromPeer(peer, id)
		if fp != nil {
			fr.mu.Lock()
			fr.cache[cacheKey] = &CacheEntry{
				Primitives: []*FederatedPrimitive{fp},
				CachedAt:   time.Now(),
				TTL:        fr.cacheTTL,
			}
			fr.mu.Unlock()
			return fp, true
		}
	}

	return nil, false
}

// List returns all primitives from local and federated peers.
func (fr *FederatedRegistry) List() []*FederatedPrimitive {
	var result []*FederatedPrimitive

	for _, p := range fr.local.List() {
		result = append(result, &FederatedPrimitive{
			Primitive: p,
			Source:    fr.namespace,
			PeerID:   "local",
		})
	}

	fr.mu.RLock()
	if entry, ok := fr.cache["list:all"]; ok && !entry.IsExpired() {
		result = append(result, entry.Primitives...)
		fr.mu.RUnlock()
		return result
	}
	fr.mu.RUnlock()

	var federated []*FederatedPrimitive
	for _, peer := range fr.ListPeers() {
		if peer.TrustLevel == TrustBlocklist {
			continue
		}
		prims := fr.fetchListFromPeer(peer)
		federated = append(federated, prims...)
	}

	if len(federated) > 0 {
		fr.mu.Lock()
		fr.cache["list:all"] = &CacheEntry{
			Primitives: federated,
			CachedAt:   time.Now(),
			TTL:        fr.cacheTTL,
		}
		fr.mu.Unlock()
		result = append(result, federated...)
	}

	return result
}

// CheckHealth performs a health check on all registered peers.
func (fr *FederatedRegistry) CheckHealth() map[string]PeerStatus {
	results := make(map[string]PeerStatus)

	peers := fr.ListPeers()
	for _, peer := range peers {
		status := fr.checkPeerHealth(peer)
		results[peer.ID] = status

		fr.mu.Lock()
		if p, ok := fr.peers[peer.ID]; ok {
			p.Status = status
			p.LastSeen = time.Now().UTC()
		}
		fr.mu.Unlock()
	}

	return results
}

// InvalidateCache clears all cached federated lookups.
func (fr *FederatedRegistry) InvalidateCache() {
	fr.mu.Lock()
	defer fr.mu.Unlock()
	fr.cache = make(map[string]*CacheEntry)
}

func (fr *FederatedRegistry) fetchFromPeer(peer *Peer, id string) *FederatedPrimitive {
	url := fmt.Sprintf("%s/.well-known/primitivelayers/primitives/%s", peer.Endpoint, id)
	resp, err := fr.client.Get(url)
	if err != nil {
		fr.updatePeerError(peer.ID, err.Error())
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var p primitives.Primitive
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil
	}

	return &FederatedPrimitive{
		Primitive: &p,
		Source:    peer.Namespace,
		PeerID:   peer.ID,
		CachedAt: time.Now(),
	}
}

func (fr *FederatedRegistry) fetchListFromPeer(peer *Peer) []*FederatedPrimitive {
	url := fmt.Sprintf("%s/.well-known/primitivelayers/primitives?per_page=100", peer.Endpoint)
	resp, err := fr.client.Get(url)
	if err != nil {
		fr.updatePeerError(peer.ID, err.Error())
		return nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil
	}

	var body struct {
		Primitives []primitives.Primitive `json:"primitives"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil
	}

	var result []*FederatedPrimitive
	for i := range body.Primitives {
		result = append(result, &FederatedPrimitive{
			Primitive: &body.Primitives[i],
			Source:    peer.Namespace,
			PeerID:   peer.ID,
			CachedAt: time.Now(),
		})
	}
	return result
}

func (fr *FederatedRegistry) checkPeerHealth(peer *Peer) PeerStatus {
	url := fmt.Sprintf("%s/.well-known/primitivelayers/health", peer.Endpoint)
	resp, err := fr.client.Get(url)
	if err != nil {
		fr.updatePeerError(peer.ID, err.Error())
		return PeerUnhealthy
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return PeerHealthy
	}
	return PeerUnhealthy
}

func (fr *FederatedRegistry) updatePeerError(peerID, errMsg string) {
	fr.mu.Lock()
	defer fr.mu.Unlock()
	if p, ok := fr.peers[peerID]; ok {
		p.LastError = errMsg
		p.Status = PeerUnhealthy
	}
}
