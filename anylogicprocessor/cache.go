package anylogicprocessor

import (
	"sync"
	"time"
)

// cacheEntry represents a single cache entry with expiration
type cacheEntry struct {
	metadata  *ModelMetadata
	expiresAt time.Time
}

// Cache is a thread-safe in-memory cache with TTL and size limits
type Cache struct {
	mu       sync.RWMutex
	data     map[string]*cacheEntry
	ttl      time.Duration
	maxSize  int
	stopChan chan struct{}
}

// NewCache creates a new cache with the specified TTL and max size
func NewCache(ttl time.Duration, maxSize int) *Cache {
	return &Cache{
		data:     make(map[string]*cacheEntry),
		ttl:      ttl,
		maxSize:  maxSize,
		stopChan: make(chan struct{}),
	}
}

// Get retrieves a value from the cache if it exists and hasn't expired.
// Returns (value, true) if found, (nil, false) if not found or expired.
// Note: value can be nil if it's an "empty" value (negative caching).
func (c *Cache) Get(key string) (*ModelMetadata, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.data[key]
	if !exists {
		return nil, false
	}

	// Check if expired
	if time.Now().After(entry.expiresAt) {
		return nil, false
	}

	return entry.metadata, true
}

// Set adds or updates a value in the cache.
// If value is nil, it's treated as an "empty" value (negative caching).
func (c *Cache) Set(key string, value *ModelMetadata) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// If cache is at max size and key doesn't exist, remove oldest entry
	if len(c.data) >= c.maxSize {
		if _, exists := c.data[key]; !exists {
			// Remove one entry (simple approach - remove first encountered)
			for k := range c.data {
				delete(c.data, k)
				break
			}
		}
	}

	c.data[key] = &cacheEntry{
		metadata:  value,
		expiresAt: time.Now().Add(c.ttl),
	}
}

// SetEmpty adds or updates an "empty" value in the cache (negative caching).
// This indicates the value is known to be unavailable.
func (c *Cache) SetEmpty(key string) {
	c.Set(key, nil)
}

// Start begins the background cleanup goroutine
func (c *Cache) Start() {
	go c.cleanup()
}

// Stop gracefully shuts down the cache and clears all entries
func (c *Cache) Stop() {
	close(c.stopChan)

	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[string]*cacheEntry)
}

// cleanup runs periodically to remove expired entries
func (c *Cache) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.removeExpired()
		case <-c.stopChan:
			return
		}
	}
}

// removeExpired removes all expired entries from the cache
func (c *Cache) removeExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, entry := range c.data {
		if now.After(entry.expiresAt) {
			delete(c.data, key)
		}
	}
}
