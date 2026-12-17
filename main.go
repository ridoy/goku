package main

import (
	"fmt"
)

type Cache struct {
	store map[string]string
}

func NewCache() *Cache {
	return &Cache{store: map[string]string{}}
}

func (c *Cache) Set(key, value string) {
	c.store[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	val, ok := c.store[key]
	return val, ok
}

type B struct{ n int }
type A struct{ b B }

func main() {
	cache := NewCache()
	cache.Set("foo", "abc")
	foo, fooOK := cache.Get("foo")
	fmt.Println(foo)
	_, barOK := cache.Get("bar")
	fmt.Println(fooOK, barOK)
}
