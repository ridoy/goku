package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"strconv"
	"strings"
	"time"
)

var (
	ErrUnknownCommand = errors.New("unknown command")
	ErrBadArgs        = errors.New("wrong number of arguments")
	ErrNotFound       = errors.New("key not found")
	ErrMalformedInput = errors.New("malformed input")
	ErrInvalidExpiry  = errors.New("invalid expire time in 'set' command")
)

var maxSeconds = math.MaxInt64 / int64(time.Second)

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
		if len(args) == 3 {
			s.Set(args[1], args[2], 0)
		} else if len(args) == 5 {
			if !strings.EqualFold(args[3], "EX") {
				return "", ErrBadArgs
			}
			n, err := strconv.Atoi(args[4])
			if err != nil {
				return "", ErrInvalidExpiry
			}
			if n <= 0 || int64(n) > maxSeconds {
				return "", ErrInvalidExpiry
			}
			ttl := time.Duration(n) * time.Second
			s.Set(args[1], args[2], ttl)
		} else {
			return "", ErrBadArgs
		}
		return "+OK\r\n", nil
	default:
	}
	return "", fmt.Errorf("%w: %q", ErrUnknownCommand, args[0])
}

// Handler for single connection
func handleConn(conn net.Conn, cache Store) {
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
	numArgs, err := readLength(r, '*', 1, 1024)
	if err != nil {
		return nil, err
	}

	args := make([]string, 0, numArgs)
	for range numArgs {
		numBytes, err := readLength(r, '$', 0, maxBulkLen)
		if err != nil {
			return nil, err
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

func readLength(r *bufio.Reader, prefix byte, lo, hi int) (int, error) {
	str, err := r.ReadString('\n')
	if errors.Is(err, io.EOF) {
		if prefix == '*' {
			return 0, io.EOF
		} else {
			return 0, io.ErrUnexpectedEOF
		}
	} else if err != nil {
		return 0, ErrMalformedInput
	}
	if str[0] != prefix {
		return 0, ErrMalformedInput
	}
	if str[len(str)-2:] != "\r\n" {
		return 0, ErrMalformedInput
	}
	length, err := strconv.Atoi(str[1 : len(str)-2])
	if err != nil {
		return 0, errors.New("could not read arg count")
	}
	if length < lo || length > hi {
		return 0, ErrMalformedInput
	}
	return length, nil
}

func main() {
	cache := NewShardedCache(100000)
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
