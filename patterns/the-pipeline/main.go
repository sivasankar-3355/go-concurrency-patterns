package main

import "fmt"

func f1(nums []int) chan int {
	chan1 := make(chan int)

	go func() {
		for _, num := range nums {
			chan1 <- num
		}
		close(chan1)
	}()

	return chan1
}

func f2(chan1 <-chan int) chan int {
	chan2 := make(chan int)

	go func() {
		for value := range chan1 {
			chan2 <- value * 2
		}
		close(chan2)
	}()

	return chan2
}

func main() {
	nums := []int{1, 2, 3, 4, 5}

	chan1 := f1(nums)
	chan2 := f2(chan1)

	for value := range chan2 {
		fmt.Println(value)
	}
}
