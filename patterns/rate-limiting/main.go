package main

import (
	"fmt"
	"time"
)

// This is simply leaky bucket algorithm
func main() {
	requests := make(chan int, 3)

	for i := 1; i <= 3; i++ {
		requests <- i
	}

	close(requests)

	myTicker := time.Tick(time.Second)

	for request := range requests {
		<-myTicker
		fmt.Printf("Processed %v\n", request)
	}

	fmt.Println("Processed all requests")
}
