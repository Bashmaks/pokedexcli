package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt	time.Time
	val			[]byte
}

type Cache struct {
	data		map[string]cacheEntry
	mu			sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	result := Cache{data: make(map[string]cacheEntry)}

	go result.reapLoop(interval)

	return &result
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	c.data[key] = cacheEntry{val: val, createdAt: time.Now()}
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if e, ok := c.data[key]; ok {
		return e.val, true
	} else {
		return nil, false
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		for range ticker.C {
			c.mu.Lock()
			for k, v := range c.data {
				if time.Since(v.createdAt) > interval {
					delete(c.data, k)
				}
			}
			c.mu.Unlock()
		}
	}()
}

// func NewCache(interval time.Duration) Cache {
// 	result := Cache{ data: make(map[string]cacheEntry) }
// 	go result.reapLoop(interval)
// 
// 	return result
// }
// 
// func (c *cache) Add(key string, val []byte) {
// 	c.mu.lock()
// 	c[key] = val
// 	c.createdat = time.now()
// 	c.mu.unlock()
// }
// 
// 
// func (c *cache) Get(key string) []byte, bool {
// 	c.mu.lock()
// 	defer c.mu.unlock()
// 
// 	if val, ok := c[key]; ok {
// 		return val, true
// 	} else {
// 		return nil, false
// 	}
// }
// 
// func (c *Cache) reapLoop(interval time.Duration) {
// 	tick := time.Tick(interval)
// 	c.mu.lock()
// 	defer c.mu.unlock()
// 
// 	for _ := range tick {
// 		for k,v := range c.data {
// 			if time.since(v.createdAt) > interval {
// 				delete(c.data, k)
// 			}
// 		}
// 	}
// }
