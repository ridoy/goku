package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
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

var (
	ErrUnknownCommand = errors.New("unknown command")
	ErrBadArgs        = errors.New("wrong number of arguments")
	ErrNotFound       = errors.New("key not found")
)

func execute(s Store, line string) (string, error) {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return "", ErrBadArgs
	}

	switch parts[0] {
	case "GET":
		if len(parts) != 2 {
			return "", ErrBadArgs
		}
		val, ok := s.Get(parts[1])
		if !ok {
			return "", fmt.Errorf("%w: %q", ErrNotFound, parts[1])
		}
		return val, nil
	case "SET":
		if len(parts) != 3 {
			return "", ErrBadArgs
		}
		s.Set(parts[1], parts[2])
		return "OK", nil
	default:
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownCommand, parts[0])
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

func raceDemo(cache *Cache) {
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cache.Set(fmt.Sprint(i), "x")
		}()
	}
	wg.Wait()
	fmt.Println(cache.Len())
}

func handleConn(conn net.Conn, cache *Cache) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		val, err := execute(cache, line)
		var response []byte
		if err != nil {
			log.Println("Error:", err)
			response = []byte("ERR " + err.Error() + "\n")
		} else {
			response = []byte(val + "\n")
		}
		if _, err := conn.Write(response); err != nil {
			log.Println("Error:", err)
			return
		}
	}
	if err := scanner.Err(); err != nil {
		log.Println("Error:", err)
	}
}

func main() {
	cache := NewCache()
	listener, err := net.Listen("tcp", ":6380")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("listening on port 6380")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error:", err)
			continue
		}
		go handleConn(conn, cache)
	}
}
