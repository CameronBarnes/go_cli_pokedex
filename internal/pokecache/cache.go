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
	mutex sync.RWMutex
	cache map[string]cacheEntry
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		sync.RWMutex{},
		map[string]cacheEntry{},
	}
	cache.reapLoop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.cache[key] = cacheEntry{time.Now(), val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	val, present := c.cache[key]
	if !present {
		return []byte{}, false
	}
	return val.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	ch := ticker.C
	go func() {
		for {
			_ = <-ch
			c.mutex.Lock()
			cutoff := time.Now().Add(-interval)
			for k, val := range c.cache {
				if val.createdAt.Before(cutoff) {
					delete(c.cache, k)
				}
			}
			c.mutex.Unlock()
		}
	}()
}
