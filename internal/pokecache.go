package internal

import (
	"sync"
	"time"
)

type cacheEntry struct{
	createdAt time.Time
	val []byte
}

type Cache struct{
	entries map[string]cacheEntry
	interval time.Duration
	mu sync.RWMutex
}

func (c *Cache) Add(key string, val []byte){
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.entries[key] = cacheEntry{
		createdAt: now,
		val: val,
	}
}
func (c *Cache) Get(key string) ([]byte, bool){
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[key]
	if !ok{
		return nil, false
	}
	return entry.val, true 
}
func (c *Cache) reapLoop(){
	ticker := time.Tick(c.interval)
	for range ticker{
		c.mu.Lock()
		for key, entry := range c.entries{
			if time.Since(entry.createdAt) > c.interval{
				delete(c.entries, key)
			}
		}
		c.mu.Unlock()
	}
}
func NewCache(time time.Duration) *Cache{
	c := &Cache{
		entries: make(map[string]cacheEntry),
		interval: time,
	}
	go c.reapLoop()
	return c
}