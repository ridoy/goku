package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestCache(t *testing.T) {
	cache := NewCache()
	_, err := execute(cache, strings.Fields("SET foo bar"))
	if err != nil {
		fmt.Println("SET foo bar error:", err)
	} else {
		fmt.Println("SET foo bar success")
	}

	val, err := execute(cache, strings.Fields("GET foo"))
	if err != nil {
		fmt.Println("GET foo error:", err)
	} else {
		fmt.Println("GET foo success, value =", val)
	}

	_, err = execute(cache, strings.Fields("SET foo bar foo"))
	if err != nil {
		fmt.Println("SET foo bar error:", err)
	} else {
		fmt.Println("SET foo bar success")
	}

	_, err = execute(cache, strings.Fields(""))
	fmt.Println("error:", err)
	_, err = execute(cache, strings.Fields("   "))
	fmt.Println("error:", err)

}
