package main

import (
	"fmt"
	"time"
)

func print(hello string) {
	for i := range 5 {
		fmt.Printf("%q  %d\n", hello, i)
		time.Sleep(time.Millisecond * 500)
	}
}

func mains() {
	// print("hello")
	// Output:
	// 	"hello"  0
	// "hello"  1
	// "hello"  2
	// "hello"  3
	// "hello"  4
	// Goroutine: add go syntax will call the print function in goroutine.
	go print("hello")
	// Output: Nothing
	// It prints nothing, why? print detached from main routine and moved to end.
	// Lets add sleep
	time.Sleep(time.Second * 2)
	// Output
	// "hello"  0
	// "hello"  1
	// "hello"  2
	// "hello"  3
	//
	// It still did not printed all, because after 2 seconds the main routine completed

	go print("Bye")
	// It also did not printed anything

	// fmt.Println("last line")
	// This last line gets printed, because its part of main routine, i.e. without go keyword

	// below call waits for user input before termination
	// Hence it will print all
	// fmt.Scanln()

	// Now here comes channel

	channel := make(chan string)

	// Below function calls takes the channel along with this. This will make sure that main
	// routine keeps alive and running until the channel is completed. and then
	// calls the main routine. It does not take the responsibility of the other goroutines
	// eg. go print("hello") or go print("Bye"). they are still running in the race condition
	go printWithChannel("message with channel", channel)
	msg := <-channel //  2. Receive the value from channel
	// The message received from the channel is printed here
	fmt.Println(msg)

	// But as you see, we have sent data to the channel after the for loop completed
	// Hence, only 1 message from the printWithChannel is received.
	// What if we want to send multiple messages via the channel to the main routines.
	// Hence comes printWithChannelMultipleMessages

	go printWithChannelMultipleMessages("message with channel 2", channel)
	for {
		// 2. Receive the result from channel
		msg, open := <-channel
		if !open {
			// 4. Got the closed channel alert, break the loop
			break
		}
		fmt.Println(msg)
	}

}

func printWithChannel(hello string, channel chan string) {
	for i := range 5 {
		fmt.Printf("%q  %d\n", hello, i)
		time.Sleep(time.Millisecond * 100)
	}
	channel <- "done" // 1: Send the value to the channel
}

func printWithChannelMultipleMessages(hello string, channel chan string) {
	for i := range 5 {
		// 1: Send the result to the channel
		channel <- fmt.Sprintf("%q  %d", hello, i)
	}
	// 3. close the channel once done
	close(channel)
}
