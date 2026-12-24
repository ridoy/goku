package main

import (
	"fmt"
)

func test() {
	cache := NewCache()
	execute(cache, "SET foo bar")
	want := "bar"
	got, err := execute(cache, "GET foo")
	if err != nil {
		fmt.Println(err)
	}
	if got != want {
		fmt.Println("whoops")
	} else {
		fmt.Println("PASS", got, "==", want)
	}
}
