package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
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
	ErrMalformedInput = errors.New("malformed input")
)

func execute(s Store, line string) (string, error) {
	args := strings.Fields(line)
	if len(args) == 0 {
		return "", ErrBadArgs
	}

	switch args[0] {
	case "GET":
		if len(args) != 2 {
			return "", ErrBadArgs
		}
		val, ok := s.Get(args[1])
		if !ok {
			return "", fmt.Errorf("%w: %q", ErrNotFound, args[1])
		}
		return val, nil
	case "SET":
		if len(args) != 3 {
			return "", ErrBadArgs
		}
		s.Set(args[1], args[2])
		return "OK", nil
	default:
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownCommand, args[0])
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

// Handler for single connection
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

func readCommand(r *bufio.Reader) ([]string, error) {
	numArgsStr, err := r.ReadString('\n')
	if err != nil {
		return nil, ErrMalformedInput
	}
	if numArgsStr[0] != '*' || numArgsStr[len(numArgsStr)-2:] != "\r\n" {
		return nil, ErrMalformedInput
	}
	numArgs, err := strconv.Atoi(numArgsStr[1 : len(numArgsStr)-2])
	if err != nil {
		return nil, ErrMalformedInput
	}
	fmt.Println(numArgsStr, numArgs)

	args := make([]string, numArgs)
	for range numArgs {
		argLenStr, err := r.ReadString('\n')
		if err != nil {
			return nil, ErrMalformedInput
		}
		if argLenStr[0] != '$' || argLenStr[len(argLenStr)-2:] != "\r\n" {
			return nil, ErrMalformedInput
		}
		numBytes, err := strconv.Atoi(argLenStr[1 : len(argLenStr)-2])
		if err != nil {
			return nil, ErrMalformedInput
		}
		fmt.Println(argLenStr, numBytes)

		buf := make([]byte, numBytes+2)
		bytesRead, err := io.ReadFull(r, buf)
		if err != nil {
			return nil, ErrMalformedInput
		}
		if bytesRead != numBytes+2 {
			return nil, ErrMalformedInput
		}
		if string(buf[len(buf)-2:]) != "\r\n" {
			return nil, ErrMalformedInput
		}
		fmt.Println(buf)
		args = append(args, string(buf[:len(buf)-2]))
		fmt.Println(args)
	}
	return args, nil
}

func main() {
	input := "*3\r\n$3\r\nSET\r\n$8\r\ngreeting\r\n$11\r\nhello\nworld\r\n"
	reader := bufio.NewReader(strings.NewReader(input))
	args, err := readCommand(reader)
	fmt.Println(args, err)
	log.Println("hello")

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
