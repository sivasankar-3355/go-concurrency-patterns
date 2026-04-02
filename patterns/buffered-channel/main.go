package main

import "fmt"

func main() {
	fruitsChannel := make(chan string, 3)
	fruits := []string{"apple", "banana", "mango"}

	for _, fruit := range fruits {
		fruitsChannel <- fruit // This will insert 3 items into the channel without blocking and waiting for a receiver
	}

	close(fruitsChannel)

	for v := range fruitsChannel {
		fmt.Println(v)
	}
}
