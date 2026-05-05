package localcache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCacheStoreAndLoad(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	p := &primitives.Primitive{
		ID:      "test-widget",
		Version: "1.0.0",
		Kind:    primitives.KindUI,
		Intent:  primitives.Intent{Primary: "test"},
	}

	err = cache.Store(p)
	require.NoError(t, err)

	loaded, err := cache.Load("test-widget")
	require.NoError(t, err)
	assert.Equal(t, "test-widget", loaded.ID)
	assert.Equal(t, "1.0.0", loaded.Version)
}

func TestCacheLoadAll(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	for _, id := range []string{"widget-a", "widget-b", "widget-c"} {
		err := cache.Store(&primitives.Primitive{
			ID: id, Version: "1.0.0", Kind: primitives.KindUI,
			Intent: primitives.Intent{Primary: "test"},
		})
		require.NoError(t, err)
	}

	reg, err := cache.LoadAll()
	require.NoError(t, err)
	assert.Equal(t, 3, reg.Count())
}

func TestCacheGenerateLockFile(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	err = cache.Store(&primitives.Primitive{
		ID: "locked-widget", Version: "2.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "test"},
	})
	require.NoError(t, err)

	lockPath := filepath.Join(dir, "pl.lock")
	err = cache.GenerateLockFile(lockPath)
	require.NoError(t, err)

	data, err := os.ReadFile(lockPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "locked-widget")
	assert.Contains(t, string(data), "2.0.0")
}

func TestCacheStatus(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	status := cache.Status()
	assert.Equal(t, dir, status.CacheDir)
	assert.Equal(t, 0, status.CachedCount)
	assert.True(t, status.IsStale)
}

func TestCacheMarkSynced(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	err = cache.MarkSynced("etag-123")
	require.NoError(t, err)
	assert.Equal(t, "etag-123", cache.GetETag())
}

func TestCachePersistence(t *testing.T) {
	dir := t.TempDir()

	// Store with first cache instance
	cache1, err := NewCache(dir)
	require.NoError(t, err)
	err = cache1.Store(&primitives.Primitive{
		ID: "persistent", Version: "1.0.0", Kind: primitives.KindUI,
		Intent: primitives.Intent{Primary: "test"},
	})
	require.NoError(t, err)

	// Load with new cache instance
	cache2, err := NewCache(dir)
	require.NoError(t, err)
	assert.Equal(t, 1, cache2.Count())
}

// --- Additional tests for DefaultCacheDir ---

func TestDefaultCacheDir_ContainsExpectedPath(t *testing.T) {
	dir := DefaultCacheDir()
	assert.Contains(t, dir, ".pl")
	assert.Contains(t, dir, "cache")
	assert.True(t, len(dir) > len(".pl/cache"))
}

func TestDefaultCacheDir_EndsWithPlCache(t *testing.T) {
	dir := DefaultCacheDir()
	assert.True(t,
		filepath.Base(dir) == "cache" &&
			filepath.Base(filepath.Dir(dir)) == ".pl",
		"expected path ending in .pl/cache, got: %s", dir)
}

// --- Additional tests for SetServerURL ---

func TestSetServerURL_ValidURL(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	err = cache.SetServerURL("https://registry.example.com")
	require.NoError(t, err)

	status := cache.Status()
	assert.Equal(t, "https://registry.example.com", status.ServerURL)
}

func TestSetServerURL_Persistence(t *testing.T) {
	dir := t.TempDir()
	cache1, err := NewCache(dir)
	require.NoError(t, err)

	err = cache1.SetServerURL("https://example.com/api")
	require.NoError(t, err)

	// Reopen cache and verify URL persisted
	cache2, err := NewCache(dir)
	require.NoError(t, err)
	status := cache2.Status()
	assert.Equal(t, "https://example.com/api", status.ServerURL)
}

func TestSetServerURL_EmptyURL(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	err = cache.SetServerURL("")
	require.NoError(t, err)
	status := cache.Status()
	assert.Equal(t, "", status.ServerURL)
}

func TestSetServerURL_URLWithTrailingSlash(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	err = cache.SetServerURL("https://example.com/")
	require.NoError(t, err)
	status := cache.Status()
	assert.Equal(t, "https://example.com/", status.ServerURL)
}

func TestCacheLoadNotCached(t *testing.T) {
	dir := t.TempDir()
	cache, err := NewCache(dir)
	require.NoError(t, err)

	_, err = cache.Load("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not cached")
}
