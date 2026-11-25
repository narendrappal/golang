package main

import (
	"fmt"
)

func printMsg(message string) {
	for i := range 5 {
		fmt.Printf("%q %d \n", message, i)
	}
}

func printMsgWithChannel(message string, channel chan string) {
	printMsg(message)
	channel <- "done" // 1. Send the message to the channel
}
func printMultipleMsgWithChannel(message string, channel chan string) {
	for i := range 5 {
		channel <- fmt.Sprintf("%s, %d", message, i)
	}
	close(channel)
}
func main() {
	// printMsg("hello")
	// go printMsg("hello")
	// time.Sleep(time.Millisecond * 2 * 1000)

	// go printMsg("Bye")
	// fmt.Println("last line")

	channel := make(chan string)

	printMsgWithChannel("hello", channel)
	msg := <-channel
	fmt.Println(msg)

	go printMultipleMsgWithChannel("sample msg", channel)

	for {
		msg, open := <-channel
		if !open {
			break
		}
		fmt.Println(msg)
	}

}
