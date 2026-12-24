package main

import (
	"bufio"
	"errors"
	"fmt"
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
