package main

import (
	"container/list"
	//	"fmt"
	"hash/fnv"
	"sync"
)

type Store interface {
	Get(key string) (string, bool)
	Set(key string, value string)
}

type NopStore struct{}

func (n NopStore) Set(key string, value string) {}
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

func (c *Cache) Set(key, value string) {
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

func (s *LRUShard) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	listElement, ok := s.items[key]
	if ok {
		s.order.MoveToFront(listElement)
		entry := listElement.Value.(*Entry)
		return entry.value, true
	}
	return "", false
}

func (s *LRUShard) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.order == nil {
		s.order = list.New()
	}
	if s.items == nil {
		s.items = make(map[string]*list.Element)
	}
	if s.items[key] != nil { // updating existing entry
		e := s.items[key]
		e.Value.(*Entry).value = value
		s.order.MoveToFront(e)
	} else { // brand new entry
		e := s.order.PushFront(&Entry{key: key, value: value})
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
	shards [numShards]*LRUShard
}

func NewShardedCache(capacity int) *ShardedCache {
	c := &ShardedCache{}
	for i := range c.shards {
		c.shards[i] = newLRUShard(capacity / numShards)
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

func (c *ShardedCache) Set(key, value string) {
	c.shardFor(key).Set(key, value)
}
