package pokecache

import (
	"sync"
	"time"
)

type cachedEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	mu       sync.Mutex
	data     map[string]cachedEntry
	interval time.Duration
}

func NewCache(d time.Duration) *Cache {
	c := &Cache{
		data:     make(map[string]cachedEntry),
		interval: d,
	}
	go c.reapLoop()
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	c.data[key] = cachedEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	e, ok := c.data[key]
	c.mu.Unlock()
	if !ok {
		return nil, false
	}
	out := make([]byte, len(e.val))
	copy(out, e.val)
	return out, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		cutoff := time.Now().Add(-c.interval)

		c.mu.Lock()
		for k, e := range c.data {
			if e.createdAt.Before(cutoff) {
				delete(c.data, k)
			}
		}
		c.mu.Unlock()
	}
}
