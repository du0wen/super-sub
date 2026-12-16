package fetcher

import (
	"sync"
	"time"
)

type cacheEntry[T any] struct {
	value     T
	expiresAt time.Time
}

// Cache is a thread-safe in-memory TTL cache with lazy expiration.
type Cache[T any] struct {
	mu    sync.RWMutex
	items map[string]cacheEntry[T]
}

// NewCache creates an empty Cache.
func NewCache[T any]() *Cache[T] {
	return &Cache[T]{
		items: make(map[string]cacheEntry[T]),
	}
}

// Get retrieves a non-expired entry from the cache.
func (c *Cache[T]) Get(key string) (T, bool) {
	c.mu.RLock()
	entry, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		var zero T
		return zero, false
	}
	if time.Now().After(entry.expiresAt) {
		c.Delete(key)
		var zero T
		return zero, false
	}
	return entry.value, true
}

// Set stores a value in the cache with the given TTL.
func (c *Cache[T]) Set(key string, val T, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	c.mu.Lock()
	c.items[key] = cacheEntry[T]{
		value:     val,
		expiresAt: time.Now().Add(ttl),
	}
	c.mu.Unlock()
}

// Delete removes a key from the cache.
func (c *Cache[T]) Delete(key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}

// Flush clears all cached entries.
func (c *Cache[T]) Flush() {
	c.mu.Lock()
	clear(c.items)
	c.mu.Unlock()
}
