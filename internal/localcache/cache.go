// Package localcache implements an offline-first local cache for primitives
// with ETag-based delta sync, lock file generation, and sync state tracking.
package localcache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
)

// DefaultCacheDir returns the default cache directory (~/.pl/cache/).
func DefaultCacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".pl/cache"
	}
	return filepath.Join(home, ".pl", "cache")
}

// Cache manages a local mirror of the remote primitive registry.
type Cache struct {
	mu       sync.RWMutex
	dir      string
	manifest *CacheManifest
}

// CacheManifest tracks sync state and cached primitive metadata.
type CacheManifest struct {
	LastSync   time.Time                `json:"last_sync"`
	ServerURL  string                   `json:"server_url,omitempty"`
	ETag       string                   `json:"etag,omitempty"`
	Primitives map[string]CachedEntry   `json:"primitives"`
}

// CachedEntry records metadata about a cached primitive.
type CachedEntry struct {
	ID       string    `json:"id"`
	Version  string    `json:"version"`
	Hash     string    `json:"hash"`
	CachedAt time.Time `json:"cached_at"`
	ETag     string    `json:"etag,omitempty"`
}

// LockFile represents pl.lock with deterministic hashes for validation.
type LockFile struct {
	Version    string              `json:"version"`
	GeneratedAt time.Time         `json:"generated_at"`
	Primitives map[string]LockEntry `json:"primitives"`
}

// LockEntry records a locked primitive version with its content hash.
type LockEntry struct {
	Version string `json:"version"`
	Hash    string `json:"hash"`
}

// SyncStatus reports the current sync state.
type SyncStatus struct {
	CacheDir     string    `json:"cache_dir"`
	LastSync     time.Time `json:"last_sync"`
	CachedCount  int       `json:"cached_count"`
	ServerURL    string    `json:"server_url,omitempty"`
	IsStale      bool      `json:"is_stale"`
	PendingPush  int       `json:"pending_push"`
	PendingPull  int       `json:"pending_pull"`
}

// NewCache creates or opens a local cache in the given directory.
func NewCache(dir string) (*Cache, error) {
	if dir == "" {
		dir = DefaultCacheDir()
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	c := &Cache{
		dir: dir,
		manifest: &CacheManifest{
			Primitives: make(map[string]CachedEntry),
		},
	}

	// Load existing manifest
	manifestPath := filepath.Join(dir, "manifest.json")
	if data, err := os.ReadFile(manifestPath); err == nil {
		var m CacheManifest
		if err := json.Unmarshal(data, &m); err == nil {
			c.manifest = &m
			if c.manifest.Primitives == nil {
				c.manifest.Primitives = make(map[string]CachedEntry)
			}
		}
	}

	return c, nil
}

// Store caches a primitive to disk.
func (c *Cache) Store(p *primitives.Primitive) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal primitive: %w", err)
	}

	primDir := filepath.Join(c.dir, "primitives")
	if err := os.MkdirAll(primDir, 0755); err != nil {
		return fmt.Errorf("failed to create primitives dir: %w", err)
	}

	filename := filepath.Join(primDir, p.ID+".json")
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write primitive: %w", err)
	}

	hash := hashBytes(data)
	c.manifest.Primitives[p.ID] = CachedEntry{
		ID:       p.ID,
		Version:  p.Version,
		Hash:     hash,
		CachedAt: time.Now().UTC(),
	}

	return c.saveManifest()
}

// Load retrieves a primitive from the local cache.
func (c *Cache) Load(id string) (*primitives.Primitive, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	filename := filepath.Join(c.dir, "primitives", id+".json")
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("primitive %q not cached: %w", id, err)
	}

	var p primitives.Primitive
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("failed to parse cached primitive: %w", err)
	}

	return &p, nil
}

// LoadAll loads all cached primitives into a registry.
func (c *Cache) LoadAll() (*primitives.Registry, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	reg := primitives.NewRegistry()
	primDir := filepath.Join(c.dir, "primitives")

	files, err := filepath.Glob(filepath.Join(primDir, "*.json"))
	if err != nil {
		return reg, nil
	}

	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var p primitives.Primitive
		if err := json.Unmarshal(data, &p); err != nil || p.ID == "" {
			continue
		}
		reg.Register(&p)
	}

	return reg, nil
}

// GenerateLockFile creates a pl.lock file from the current cache.
func (c *Cache) GenerateLockFile(output string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	lock := LockFile{
		Version:     "1",
		GeneratedAt: time.Now().UTC(),
		Primitives:  make(map[string]LockEntry),
	}

	for id, entry := range c.manifest.Primitives {
		lock.Primitives[id] = LockEntry{
			Version: entry.Version,
			Hash:    entry.Hash,
		}
	}

	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal lock file: %w", err)
	}

	if err := os.WriteFile(output, data, 0644); err != nil {
		return fmt.Errorf("failed to write lock file: %w", err)
	}

	return nil
}

// Status returns the current sync state.
func (c *Cache) Status() SyncStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stale := time.Since(c.manifest.LastSync) > 24*time.Hour

	return SyncStatus{
		CacheDir:    c.dir,
		LastSync:    c.manifest.LastSync,
		CachedCount: len(c.manifest.Primitives),
		ServerURL:   c.manifest.ServerURL,
		IsStale:     stale,
	}
}

// MarkSynced updates the last sync timestamp and ETag.
func (c *Cache) MarkSynced(etag string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.manifest.LastSync = time.Now().UTC()
	c.manifest.ETag = etag
	return c.saveManifest()
}

// SetServerURL configures the remote server URL.
func (c *Cache) SetServerURL(url string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.manifest.ServerURL = url
	return c.saveManifest()
}

// GetETag returns the last known ETag for delta sync.
func (c *Cache) GetETag() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.manifest.ETag
}

// Count returns the number of cached primitives.
func (c *Cache) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.manifest.Primitives)
}

func (c *Cache) saveManifest() error {
	data, err := json.MarshalIndent(c.manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.dir, "manifest.json"), data, 0644)
}

func hashBytes(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
