package main

import (
	"fmt"
	"time"
)

func BasicChannel() {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := range 5 {
			ch <- i
		}
	}()
	// time.Sleep(time.Millisecond * 500)
	// for i := range ch {
	// 	fmt.Println(i)
	// }
	for {
		ch, open := <-ch
		if !open {
			break
		}
		fmt.Println(ch)
	}
}

// When sender and receiver are not in sync
// here we have create bufferred channel of size 3
func BufferredChannel() {
	ch := make(chan int, 3)
	ch <- 10
	ch <- 20
	close(ch)
	time.Sleep(1000 * time.Millisecond)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

func CommunicateBetweenTwoChannels() {
	// Create two channels: once for sending number and another for receiving squared numbers
	numbers := make(chan int)
	squaredNumbers := make(chan int)

	go SendNumbers(numbers)
	go SendSquaredNumbers(numbers, squaredNumbers)

	for squared := range squaredNumbers {
		fmt.Println(squared)
	}
}

func SendSquaredNumbers(numbers <-chan int, squaredNumbers chan int) {
	defer close(squaredNumbers)
	for num := range numbers {
		squared := num * num
		squaredNumbers <- squared
	}
}
func SendNumbers(numbers chan int) {
	defer close(numbers)
	for i := range 5 {
		numbers <- i
	}
}
func main() {
	// BasicChannel()
	// BufferredChannel()
	CommunicateBetweenTwoChannels()
}
