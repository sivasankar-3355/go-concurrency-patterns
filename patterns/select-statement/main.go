package main

import (
	"fmt"
	"time"
)

func f1(myChannel chan<- int) {
	myChannel <- 10
}

func f2(myChannel chan<- int) {
	time.Sleep(time.Second)
	myChannel <- 20
}

func main() {
	myChannel := make(chan int)
	myChannel1 := make(chan int)

	go f1(myChannel)
	go f2(myChannel1)

	select {
	case v1 := <-myChannel:
		fmt.Println(v1)
	case v2 := <-myChannel1:
		fmt.Println(v2)
	}
}
