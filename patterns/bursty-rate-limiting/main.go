package main

import (
	"fmt"
	"time"
)

// This is simply token bucket algorithm
func main() {
	// Gather all requests
	requests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)

	burstyLimiter := make(chan time.Time, 3)
	for range 3 {
		burstyLimiter <- time.Now()
	}

	go func() {
		for v := range time.Tick(time.Millisecond * 200) {
			burstyLimiter <- v
		}
	}()

	for request := range requests {
		<-burstyLimiter
		fmt.Printf("Processed %v\n", request)
	}
}
