// Package cache implements an in-memory LRU cache for validated compositions
// with hash-based keys, TTL-based expiration, and registry change invalidation.
package cache

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/subscribe"
)

// Entry stores a cached validation result.
type Entry struct {
	Key       string
	Result    compose.ValidateResponse
	Hash      string
	CreatedAt time.Time
	ExpiresAt time.Time
	HitCount  int64
	prev      *Entry
	next      *Entry
}

// Stats holds cache performance metrics.
type Stats struct {
	Hits         int64 `json:"hits"`
	Misses       int64 `json:"misses"`
	Evictions    int64 `json:"evictions"`
	Invalidations int64 `json:"invalidations"`
	Size         int   `json:"size"`
	MaxSize      int   `json:"max_size"`
	HitRate      float64 `json:"hit_rate"`
}

// LRUCache is a thread-safe LRU cache for composition validation results.
type LRUCache struct {
	mu        sync.RWMutex
	items     map[string]*Entry
	head      *Entry // most recently used
	tail      *Entry // least recently used
	maxSize   int
	ttl       time.Duration
	hits      int64
	misses    int64
	evictions int64
	invalidations int64
}

// NewLRUCache creates a new LRU cache with the given max size and TTL.
func NewLRUCache(maxSize int, ttl time.Duration) *LRUCache {
	if maxSize <= 0 {
		maxSize = 1000
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &LRUCache{
		items:   make(map[string]*Entry),
		maxSize: maxSize,
		ttl:     ttl,
	}
}

// Get retrieves a cached validation result by composition hash.
func (c *LRUCache) Get(key string) (*compose.ValidateResponse, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.items[key]
	if !ok {
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	// Check expiration
	if time.Now().After(entry.ExpiresAt) {
		c.removeEntry(entry)
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	// Move to front (most recently used)
	c.moveToFront(entry)
	atomic.AddInt64(&entry.HitCount, 1)
	atomic.AddInt64(&c.hits, 1)
	return &entry.Result, true
}

// Put stores a validation result in the cache.
func (c *LRUCache) Put(key string, result compose.ValidateResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Update existing entry
	if entry, ok := c.items[key]; ok {
		entry.Result = result
		entry.CreatedAt = time.Now()
		entry.ExpiresAt = time.Now().Add(c.ttl)
		c.moveToFront(entry)
		return
	}

	// Evict if at capacity
	for len(c.items) >= c.maxSize {
		c.evictLRU()
	}

	entry := &Entry{
		Key:       key,
		Result:    result,
		Hash:      key,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(c.ttl),
	}

	c.items[key] = entry
	c.addToFront(entry)
}

// CompositionKey computes a cache key from a composition tree.
func CompositionKey(tree *compose.CompositionTree) string {
	data, _ := json.Marshal(tree)
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}

// Invalidate removes a specific entry.
func (c *LRUCache) Invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if entry, ok := c.items[key]; ok {
		c.removeEntry(entry)
		atomic.AddInt64(&c.invalidations, 1)
	}
}

// InvalidateAll clears the entire cache.
func (c *LRUCache) InvalidateAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	atomic.AddInt64(&c.invalidations, int64(len(c.items)))
	c.items = make(map[string]*Entry)
	c.head = nil
	c.tail = nil
}

// Size returns the number of entries in the cache.
func (c *LRUCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// Stats returns cache performance statistics.
func (c *LRUCache) Stats() Stats {
	hits := atomic.LoadInt64(&c.hits)
	misses := atomic.LoadInt64(&c.misses)
	total := hits + misses
	var hitRate float64
	if total > 0 {
		hitRate = float64(hits) / float64(total)
	}

	return Stats{
		Hits:          hits,
		Misses:        misses,
		Evictions:     atomic.LoadInt64(&c.evictions),
		Invalidations: atomic.LoadInt64(&c.invalidations),
		Size:          c.Size(),
		MaxSize:       c.maxSize,
		HitRate:       hitRate,
	}
}

// ConnectToHub subscribes to registry changes and invalidates cache on updates.
func (c *LRUCache) ConnectToHub(hub *subscribe.Hub) {
	sub := hub.Subscribe(subscribe.SubscriptionFilter{
		EventTypes: []subscribe.EventType{
			subscribe.EventPrimitiveUpdated,
			subscribe.EventPrimitiveRemoved,
		},
	})

	go func() {
		for {
			select {
			case <-sub.Done():
				return
			case <-sub.Events:
				c.InvalidateAll()
			}
		}
	}()
}

// LRU doubly-linked list operations

func (c *LRUCache) addToFront(entry *Entry) {
	entry.prev = nil
	entry.next = c.head
	if c.head != nil {
		c.head.prev = entry
	}
	c.head = entry
	if c.tail == nil {
		c.tail = entry
	}
}

func (c *LRUCache) removeEntry(entry *Entry) {
	if entry.prev != nil {
		entry.prev.next = entry.next
	} else {
		c.head = entry.next
	}
	if entry.next != nil {
		entry.next.prev = entry.prev
	} else {
		c.tail = entry.prev
	}
	delete(c.items, entry.Key)
}

func (c *LRUCache) moveToFront(entry *Entry) {
	if entry == c.head {
		return
	}
	c.removeEntry(entry)
	c.items[entry.Key] = entry
	c.addToFront(entry)
}

func (c *LRUCache) evictLRU() {
	if c.tail == nil {
		return
	}
	c.removeEntry(c.tail)
	atomic.AddInt64(&c.evictions, 1)
}

// ETagMiddleware provides HTTP caching headers for API responses.
type ETagMiddleware struct {
	cache *LRUCache
}

// NewETagMiddleware creates a new ETag middleware.
func NewETagMiddleware(cache *LRUCache) *ETagMiddleware {
	return &ETagMiddleware{cache: cache}
}

// GenerateETag computes an ETag from response data.
func GenerateETag(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf(`"%x"`, hash[:8])
}
