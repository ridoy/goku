package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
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
}

func NewCache() *Cache {
	return &Cache{store: map[string]string{}}
}

func (c *Cache) Set(key, value string) {
	if c.store == nil {
		c.store = make(map[string]string)
	}
	c.store[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	val, ok := c.store[key]
	return val, ok
}

func pop(s *[]int) (int, bool) {
	if len(*s) == 0 {
		return 0, false
	}
	lastel := (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	return lastel, true
}

func countBytes(r io.Reader) (int, error) {
	total := 0
	buf := make([]byte, 4)
	for {
		n, err := r.Read(buf)
		total += n
		if errors.Is(err, io.EOF) {
			return total, nil
		} else if err != nil {
			return total, err
		}
	}

}

func main() {
	cache := NewCache()
	cache.Set("foo", "abc")
	foo, fooOK := cache.Get("foo")
	fmt.Println(foo)
	_, barOK := cache.Get("bar")
	fmt.Println(fooOK, barOK)
	emptySlice := make([]int, 0, 10)
	sliceWithAFew := []int{1, 2, 3}
	popEmpty, popEmptyOK := pop(&emptySlice)
	popFew, popFewOK := pop(&sliceWithAFew)
	fmt.Println(popEmpty, popEmptyOK, popFew, popFewOK)
	fmt.Println(sliceWithAFew)

	total, err := countBytes(strings.NewReader("SET foo bar"))
	fmt.Println(total, err)

}
