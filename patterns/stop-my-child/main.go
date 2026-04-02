package main

import (
	"fmt"
	"time"
)

func f1(done <-chan bool) {
	for {
		select {
		case <-done:
			fmt.Println("Stopped")
			return
		default:
			fmt.Println("Working")
		}
	}
}

func main() {
	doneChannel := make(chan bool)

	go f1(doneChannel)

	time.Sleep(time.Second * 3)

	doneChannel <- true
}
