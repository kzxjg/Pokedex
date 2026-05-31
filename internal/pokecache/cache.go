package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	cached   map[string]cacheEntry
	mu       sync.Mutex
	interval time.Duration
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		cached:   make(map[string]cacheEntry),
		interval: interval,
	}
	go c.reapLoop()
	return c
}

// Cache add method
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	new_cache := cacheEntry{
		val:       val,
		createdAt: time.Now(),
	}
	c.cached[key] = new_cache
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	entry, exists := c.cached[key]
	if !exists {
		c.mu.Unlock()
		return nil, false
	}
	c.mu.Unlock()
	return entry.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.mu.Lock()
		for key, entry := range c.cached {
			if entry.createdAt.Before(time.Now().Add(-c.interval)) {
				delete(c.cached, key)
			}
		}
		c.mu.Unlock()
	}
}
