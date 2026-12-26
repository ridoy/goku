package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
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

func execute(s Store, args []string) (string, error) {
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
		return fmt.Sprintf("$%d\r\n%s\r\n", len(val), val), nil
	case "SET":
		if len(args) != 3 {
			return "", ErrBadArgs
		}
		s.Set(args[1], args[2])
		return "+OK\r\n", nil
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
	log.Println("Connection opened.")
	reader := bufio.NewReader(conn)
	maxBulkLen := 1024 * 1024 // 1 MB
	for {
		args, err := readCommand(reader, maxBulkLen)
		var response []byte
		if errors.Is(err, io.EOF) {
			return
		} else if errors.Is(err, io.ErrUnexpectedEOF) {
			log.Printf("connection terminated, unexpected EOF")
			return
		} else if err != nil {
			response = []byte("-ERR Protocol error: " + err.Error() + "\r\n")
			if _, err := conn.Write(response); err != nil {
				log.Println("Error:", err)
				return
			}
			return
		}

		val, err := execute(cache, args)
		if errors.Is(err, ErrNotFound) {
			response = []byte("$-1\r\n")
		} else if err != nil {
			response = []byte("-ERR " + err.Error() + "\r\n")
		} else {
			response = []byte(val)
		}
		if _, err := conn.Write(response); err != nil {
			log.Println("Error:", err)
			return
		}
	}
}

func readCommand(r *bufio.Reader, maxBulkLen int) ([]string, error) {
	numArgsStr, err := r.ReadString('\n')
	if errors.Is(err, io.EOF) {
		return nil, io.EOF
	} else if err != nil {
		return nil, ErrMalformedInput
	}
	if numArgsStr[0] != '*' || numArgsStr[len(numArgsStr)-2:] != "\r\n" {
		return nil, errors.New("command did not start with *")
	}
	numArgs, err := strconv.Atoi(numArgsStr[1 : len(numArgsStr)-2])
	if err != nil {
		return nil, errors.New("could not read arg count")
	}
	if numArgs < 1 || numArgs > 1024 {
		return nil, ErrMalformedInput
	}

	args := make([]string, 0, numArgs)
	for range numArgs {
		argLenStr, err := r.ReadString('\n')
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		} else if err != nil {
			return nil, errors.New("could not read arg length")
		}
		if argLenStr[0] != '$' || argLenStr[len(argLenStr)-2:] != "\r\n" {
			return nil, ErrMalformedInput
		}
		numBytes, err := strconv.Atoi(argLenStr[1 : len(argLenStr)-2])
		if err != nil {
			return nil, ErrMalformedInput
		}
		if numBytes < 0 || numBytes > maxBulkLen {
			return nil, ErrMalformedInput
		}

		buf := make([]byte, numBytes+2)
		bytesRead, err := io.ReadFull(r, buf)
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		} else if err != nil {
			return nil, ErrMalformedInput
		}
		if bytesRead != numBytes+2 {
			return nil, ErrMalformedInput
		}
		if string(buf[len(buf)-2:]) != "\r\n" {
			return nil, ErrMalformedInput
		}
		args = append(args, string(buf[:len(buf)-2]))
	}
	return args, nil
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
