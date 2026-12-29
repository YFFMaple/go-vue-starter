package cache

import (
	"sync"
	"testing"
	"time"
)

func TestExpiryAndEviction(t *testing.T) {
	c := New[string, int](2, time.Minute)
	now := time.Unix(0, 0)
	c.now = func() time.Time { return now }
	c.Set("a", 1)
	c.Set("b", 2)
	now = now.Add(30 * time.Second)
	c.Get("a")
	c.Set("c", 3)
	if _, ok := c.Get("b"); ok {
		t.Fatal("least recently used key retained")
	}
	c.Set("c", 4)
	now = now.Add(30 * time.Second)
	if _, ok := c.Get("a"); ok {
		t.Fatal("read extended TTL")
	}
	if v, ok := c.Get("c"); !ok || v != 4 {
		t.Fatal("updated value lost")
	}
	c.Delete("c")
	if _, ok := c.Get("c"); ok {
		t.Fatal("deleted key returned")
	}
}

func TestConcurrentEviction(t *testing.T) {
	c := New[int, int](8, time.Minute)
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			for j := range 200 {
				k := (i + j) % 32
				c.Set(k, k)
				if v, ok := c.Get(k); ok && v != k {
					t.Errorf("wrong value %d for %d", v, k)
				}
				if j%5 == 0 {
					c.Delete(k)
				}
			}
		})
	}
	wg.Wait()
	if len(c.items) > 8 || len(c.items) != c.order.Len() {
		t.Fatal("capacity or index mismatch")
	}
}
