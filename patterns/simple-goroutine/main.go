package main

import (
	"fmt"
	"time"
)

func f1(msg string, isSync bool) {
	if isSync {
		time.Sleep(time.Second)
	}

	fmt.Println(msg)
}

func main() {
	go f1("this is from goroutine", false)
	f1("this is normal call", true)

	// time.Sleep(time.Second)
}
