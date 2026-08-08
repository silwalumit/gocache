package cache

import (
	"context"
	"sync"
	"time"
)

type cacheItem struct {
	value []byte
	ttl   int64
}

func (i *cacheItem) isExpired() bool {
	return i.ttl > 0 && time.Now().UnixNano() >= i.ttl
}

type Cache struct {
	mu    sync.Mutex
	items map[string]cacheItem
}

func New() *Cache {
	return &Cache{items: make(map[string]cacheItem)}
}

func (c *Cache) StartCleaner(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				now := time.Now().UnixNano()
				c.mu.Lock()
				for k, v := range c.items {
					if v.ttl > 0 && now >= v.ttl {
						delete(c.items, k)
					}
				}
				c.mu.Unlock()
			}
		}
	}()
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, found := c.items[key]
	if !found {
		return nil, false
	}

	if item.isExpired() {
		delete(c.items, key)
		return nil, false
	}

	return item.value, true
}

func (c *Cache) Set(key string, value []byte, ttl time.Duration) {
	if ttl == 0 {
		ttl = 24 * time.Hour
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = cacheItem{
		value: value,
		ttl:   time.Now().Add(ttl).UnixNano(),
	}
}
