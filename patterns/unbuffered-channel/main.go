package main

import (
	"fmt"
	"time"
)

func f1(myChannel chan<- int, myNum int) {
	time.Sleep(time.Second)
	myChannel <- myNum
	time.Sleep(time.Second)
	fmt.Println("sent to channel")
}

func main() {
	myChannel := make(chan int)

	go f1(myChannel, 10)

	myNum := <-myChannel

	fmt.Println(myNum)

	// time.Sleep(time.Second)
}
