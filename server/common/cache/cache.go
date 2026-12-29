// Package cache provides a bounded process-local cache. Values must be immutable or copied by the caller.
package cache

import (
	"container/list"
	"sync"
	"time"
)

type entry[K comparable, V any] struct {
	key     K
	value   V
	expires time.Time
}

type Local[K comparable, V any] struct {
	mu       sync.Mutex
	items    map[K]*list.Element
	order    list.List
	capacity int
	ttl      time.Duration
	now      func() time.Time
}

// New creates an LRU cache with expiry measured from the last write.
func New[K comparable, V any](capacity int, ttl time.Duration) *Local[K, V] {
	if capacity <= 0 || ttl <= 0 {
		panic("cache capacity and TTL must be positive")
	}
	return &Local[K, V]{items: make(map[K]*list.Element), capacity: capacity, ttl: ttl, now: time.Now}
}

func (c *Local[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.items[key]; e != nil {
		item := e.Value.(entry[K, V])
		if c.now().Before(item.expires) {
			c.order.MoveToFront(e)
			return item.value, true
		}
		c.remove(e)
	}
	var zero V
	return zero, false
}

func (c *Local[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item := entry[K, V]{key, value, c.now().Add(c.ttl)}
	if e := c.items[key]; e != nil {
		e.Value = item
		c.order.MoveToFront(e)
		return
	}
	if c.order.Len() == c.capacity {
		c.remove(c.order.Back())
	}
	c.items[key] = c.order.PushFront(item)
}

func (c *Local[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.items[key]; e != nil {
		c.remove(e)
	}
}

func (c *Local[K, V]) remove(e *list.Element) {
	delete(c.items, c.order.Remove(e).(entry[K, V]).key)
}
