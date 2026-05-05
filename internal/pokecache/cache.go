package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct{
	createdAt time.Time
	val []byte
}

type Cache struct {
	entries map[string]cacheEntry
	mutex sync.Mutex
	interval time.Duration
}


func NewCache(interval time.Duration) *Cache {
	// create a new NewCache
	cache := &Cache{
		entries: make(map[string]cacheEntry),
		interval: interval,
	}

	// Start the cleanup worker in background
	go cache.reapLoop()

	return cache
}


func (c *Cache) Add(key string, val []byte){
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.entries[key] = cacheEntry{
		time.Now(),
		val,
	}
}

func (c *Cache) Get(key string)([]byte, bool){
	c.mutex.Lock()
	defer c.mutex.Unlock()

	entry, exists := c.entries[key]
	if !exists {
		return nil, false
	}

	return entry.val, true
}

func (c *Cache) reapLoop(){
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mutex.Lock()
		defer c.mutex.Unlock()

		now := time.Now()

		for key,entry := range c.entries {
			if now.Sub(entry.createdAt) >= c.interval {
				delete(c.entries, key)
			}
		}
	}
}