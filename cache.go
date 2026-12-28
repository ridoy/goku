package main

import (
	"container/list"
	//	"fmt"
	"hash/fnv"
	"sync"
	"time"
)

type Store interface {
	Get(key string) (string, bool)
	Set(key string, value string, ttl time.Duration)
}

type NopStore struct{}

func (n NopStore) Set(key string, value string, ttl time.Duration) {}
func (n NopStore) Get(key string) (string, bool) {
	return "", false
}

type Cache struct {
	store map[string]string
	mu    sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{store: map[string]string{}}
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.store[key]
	return val, ok
}

func (c *Cache) Set(key, value string, ttl time.Duration) {
	// ttl is ignored, since Cache is no longer used
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.store == nil {
		c.store = make(map[string]string)
	}
	c.store[key] = value
}

func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.store)
}

type Entry struct {
	key, value string
	expiresAt  time.Time
}

func (e *Entry) expired(now time.Time) bool {
	return !e.expiresAt.IsZero() && e.expiresAt.Before(now)
}

type LRUShard struct {
	mu       sync.Mutex
	items    map[string]*list.Element
	order    *list.List
	capacity int
}

func newLRUShard(capacity int) *LRUShard {
	return &LRUShard{capacity: capacity}
}

func (s *LRUShard) evict(key string) {
	e := s.items[key]
	s.order.Remove(e)
	delete(s.items, key)
}

func (s *LRUShard) removeExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, e := range s.items {
		entry := e.Value.(*Entry)
		if entry.expired(time.Now()) {
			s.evict(key)
		}
	}
}

func (s *LRUShard) reap(stop chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.removeExpired()
		case <-stop:
			return
		}
	}
}

func (s *LRUShard) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	listElement, ok := s.items[key]
	if ok {
		s.order.MoveToFront(listElement)
		entry := listElement.Value.(*Entry)
		if entry.expired(time.Now()) {
			s.evict(key)
			return "", false
		}
		return entry.value, true
	}
	return "", false
}

func (s *LRUShard) Set(key, value string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.order == nil {
		s.order = list.New()
	}
	if s.items == nil {
		s.items = make(map[string]*list.Element)
	}
	expiresAt := time.Time{}
	if ttl != 0 {
		expiresAt = time.Now().Add(ttl)
	}
	if s.items[key] != nil { // updating existing entry
		e := s.items[key]
		e.Value.(*Entry).value = value
		e.Value.(*Entry).expiresAt = expiresAt
		s.order.MoveToFront(e)
	} else { // brand new entry
		e := s.order.PushFront(&Entry{key: key, value: value, expiresAt: expiresAt})
		s.items[key] = e
		if s.order.Len() > s.capacity {
			// evict LRU
			lru := s.order.Back()
			s.order.Remove(lru)
			entry := lru.Value.(*Entry)
			delete(s.items, entry.key)
		}
	}
}

const numShards = 16

type ShardedCache struct {
	shards   [numShards]*LRUShard
	stop     chan struct{}
	stopOnce sync.Once
}

func NewShardedCache(capacity int) *ShardedCache {
	c := &ShardedCache{stop: make(chan struct{})}
	for i := range c.shards {
		c.shards[i] = newLRUShard(capacity / numShards)
		go c.shards[i].reap(c.stop)
	}
	return c
}

func (c *ShardedCache) shardFor(key string) *LRUShard {
	h := fnv.New32a()
	h.Write([]byte(key))
	return c.shards[h.Sum32()%numShards]
}

func (c *ShardedCache) Get(key string) (string, bool) {
	return c.shardFor(key).Get(key)
}

func (c *ShardedCache) Set(key, value string, ttl time.Duration) {
	c.shardFor(key).Set(key, value, ttl)
}

func (c *ShardedCache) Close() {
	// stop all reapers
	c.stopOnce.Do(func() { close(c.stop) })
}
