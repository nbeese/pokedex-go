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
	CacheData map[string]cacheEntry
	cu        sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		CacheData: make(map[string]cacheEntry),
	}
	go c.reapLoop(interval)
	return c
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	for range ticker.C {
		c.cu.Lock()
		for key := range c.CacheData {
			timeSinceCreation := time.Since((c.CacheData[key].createdAt))
			if timeSinceCreation > interval  {
				delete(c.CacheData, key)
			}
		}
		c.cu.Unlock()
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.cu.Lock()
	defer c.cu.Unlock()
	c.CacheData[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.cu.Lock()
	defer c.cu.Unlock()
	entry, ok := c.CacheData[key]
	if !ok {
		return nil, false
	}
	return entry.val, true
}
