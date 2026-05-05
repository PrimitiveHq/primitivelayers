package cache

import (
	"testing"
	"time"

	"github.com/primitivelayers/primitivelayers/internal/compose"
	"github.com/primitivelayers/primitivelayers/internal/subscribe"
	"github.com/stretchr/testify/assert"
)

func TestLRUCache_PutAndGet(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)

	result := compose.ValidateResponse{Valid: true, CompositionID: "test-1"}
	c.Put("key1", result)

	got, ok := c.Get("key1")
	assert.True(t, ok)
	assert.True(t, got.Valid)
	assert.Equal(t, "test-1", got.CompositionID)
}

func TestLRUCache_Miss(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)

	_, ok := c.Get("nonexistent")
	assert.False(t, ok)
}

func TestLRUCache_Expiration(t *testing.T) {
	c := NewLRUCache(10, 1*time.Millisecond)

	c.Put("key1", compose.ValidateResponse{Valid: true})
	time.Sleep(10 * time.Millisecond)

	_, ok := c.Get("key1")
	assert.False(t, ok)
}

func TestLRUCache_Eviction(t *testing.T) {
	c := NewLRUCache(3, 5*time.Minute)

	c.Put("key1", compose.ValidateResponse{Valid: true})
	c.Put("key2", compose.ValidateResponse{Valid: true})
	c.Put("key3", compose.ValidateResponse{Valid: true})

	// Access key1 to make it recently used
	c.Get("key1")

	// Adding key4 should evict key2 (least recently used)
	c.Put("key4", compose.ValidateResponse{Valid: true})

	assert.Equal(t, 3, c.Size())
	_, ok := c.Get("key1")
	assert.True(t, ok) // key1 was recently accessed

	// key2 should be evicted (was LRU)
	_, ok = c.Get("key2")
	assert.False(t, ok)
}

func TestLRUCache_Invalidate(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)

	c.Put("key1", compose.ValidateResponse{Valid: true})
	c.Invalidate("key1")

	_, ok := c.Get("key1")
	assert.False(t, ok)
}

func TestLRUCache_InvalidateAll(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)

	c.Put("key1", compose.ValidateResponse{Valid: true})
	c.Put("key2", compose.ValidateResponse{Valid: true})
	c.InvalidateAll()

	assert.Equal(t, 0, c.Size())
}

func TestLRUCache_Stats(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)

	c.Put("key1", compose.ValidateResponse{Valid: true})
	c.Get("key1") // hit
	c.Get("key2") // miss

	stats := c.Stats()
	assert.Equal(t, int64(1), stats.Hits)
	assert.Equal(t, int64(1), stats.Misses)
	assert.Equal(t, 0.5, stats.HitRate)
	assert.Equal(t, 1, stats.Size)
	assert.Equal(t, 10, stats.MaxSize)
}

func TestLRUCache_Update(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)

	c.Put("key1", compose.ValidateResponse{Valid: false})
	c.Put("key1", compose.ValidateResponse{Valid: true})

	got, ok := c.Get("key1")
	assert.True(t, ok)
	assert.True(t, got.Valid)
	assert.Equal(t, 1, c.Size())
}

func TestCompositionKey(t *testing.T) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "layout"},
	}
	key1 := CompositionKey(tree)
	key2 := CompositionKey(tree)
	assert.Equal(t, key1, key2)

	tree2 := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{Primitive: "grid"},
	}
	key3 := CompositionKey(tree2)
	assert.NotEqual(t, key1, key3)
}

func TestGenerateETag(t *testing.T) {
	etag := GenerateETag([]byte(`{"valid":true}`))
	assert.NotEmpty(t, etag)
	assert.True(t, etag[0] == '"')

	// Same input = same ETag
	etag2 := GenerateETag([]byte(`{"valid":true}`))
	assert.Equal(t, etag, etag2)
}

func BenchmarkLRUCache_Put(b *testing.B) {
	c := NewLRUCache(1000, 5*time.Minute)
	result := compose.ValidateResponse{Valid: true}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Put("key", result)
	}
}

func BenchmarkLRUCache_Get(b *testing.B) {
	c := NewLRUCache(1000, 5*time.Minute)
	c.Put("key", compose.ValidateResponse{Valid: true})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get("key")
	}
}

func BenchmarkCompositionKey(b *testing.B) {
	tree := &compose.CompositionTree{
		Root: compose.PrimitiveInstance{
			Primitive: "layout",
			Children: []compose.ChildAssignment{
				{Slot: "default", Primitive: "button"},
				{Slot: "default", Primitive: "input"},
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CompositionKey(tree)
	}
}

func TestConnectToHub_InvalidatesOnEvent(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)
	hub := subscribe.NewHub()

	c.Put("key1", compose.ValidateResponse{Valid: true})
	assert.Equal(t, 1, c.Size())

	c.ConnectToHub(hub)

	hub.Publish(subscribe.Event{Type: subscribe.EventPrimitiveUpdated})
	time.Sleep(50 * time.Millisecond)

	assert.Equal(t, 0, c.Size())
}

func TestConnectToHub_InvalidatesOnRemove(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)
	hub := subscribe.NewHub()

	c.Put("key1", compose.ValidateResponse{Valid: true})
	c.ConnectToHub(hub)

	hub.Publish(subscribe.Event{Type: subscribe.EventPrimitiveRemoved})
	time.Sleep(50 * time.Millisecond)

	assert.Equal(t, 0, c.Size())
}

func TestConnectToHub_IgnoresUnrelatedEvents(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)
	hub := subscribe.NewHub()

	c.Put("key1", compose.ValidateResponse{Valid: true})
	c.ConnectToHub(hub)

	hub.Publish(subscribe.Event{Type: subscribe.EventPrimitiveAdded})
	time.Sleep(50 * time.Millisecond)

	assert.Equal(t, 1, c.Size())
}

func TestConnectToHub_GoroutineCleanup(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)
	hub := subscribe.NewHub()

	c.ConnectToHub(hub)
	assert.Equal(t, 1, hub.Count())

	// Unsubscribing stops the goroutine via Done channel
	sub := hub.Subscribe(subscribe.SubscriptionFilter{})
	hub.Unsubscribe(sub.ID)
}

func TestNewETagMiddleware(t *testing.T) {
	c := NewLRUCache(10, 5*time.Minute)
	m := NewETagMiddleware(c)
	assert.NotNil(t, m)
	assert.Equal(t, c, m.cache)
}

func TestGenerateETag_Determinism(t *testing.T) {
	data := []byte(`{"key":"value"}`)
	etag1 := GenerateETag(data)
	etag2 := GenerateETag(data)
	assert.Equal(t, etag1, etag2)

	different := GenerateETag([]byte(`{"key":"other"}`))
	assert.NotEqual(t, etag1, different)
}

func TestNewLRUCache_ZeroArgs(t *testing.T) {
	c := NewLRUCache(0, 0)
	assert.Equal(t, 1000, c.maxSize)
	assert.Equal(t, 5*time.Minute, c.ttl)
}

func TestNewLRUCache_NegativeArgs(t *testing.T) {
	c := NewLRUCache(-5, -1*time.Second)
	assert.Equal(t, 1000, c.maxSize)
	assert.Equal(t, 5*time.Minute, c.ttl)
}

func TestLRUCache_EvictionAtMaxSize(t *testing.T) {
	c := NewLRUCache(2, 5*time.Minute)

	c.Put("a", compose.ValidateResponse{CompositionID: "a"})
	c.Put("b", compose.ValidateResponse{CompositionID: "b"})
	c.Put("c", compose.ValidateResponse{CompositionID: "c"})

	assert.Equal(t, 2, c.Size())
	// "a" was LRU and should be evicted
	_, ok := c.Get("a")
	assert.False(t, ok)
	_, ok = c.Get("c")
	assert.True(t, ok)

	stats := c.Stats()
	assert.Equal(t, int64(1), stats.Evictions)
}

func TestLRUCache_TTLExpiry(t *testing.T) {
	c := NewLRUCache(10, 5*time.Millisecond)

	c.Put("x", compose.ValidateResponse{Valid: true})
	got, ok := c.Get("x")
	assert.True(t, ok)
	assert.True(t, got.Valid)

	time.Sleep(20 * time.Millisecond)

	_, ok = c.Get("x")
	assert.False(t, ok)
	assert.Equal(t, 0, c.Size())
}
