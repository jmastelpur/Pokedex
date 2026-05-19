package pokecache

import "time"

type Cache struct {
	Cache map[string]cacheEntry
}

type cacheEntry struct {
	createdAt time.Time
	Value     []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		Cache: make(map[string]cacheEntry),
	}
	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) Get(key string) ([]byte, bool) {
	entry, exists := c.Cache[key]
	if !exists {
		return nil, false
	}
	return entry.Value, true
}

func (c *Cache) Add(key string, value []byte) {
	c.Cache[key] = cacheEntry{
		createdAt: time.Now(),
		Value:     value,
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		<-ticker.C
		now := time.Now()
		for key, entry := range c.Cache {
			if now.Sub(entry.createdAt) > interval {
				delete(c.Cache, key)
			}
		}
	}
}
