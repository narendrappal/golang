package main

import "fmt"

func main() {
	ch := make(chan int)
	// if there is no sender, the receiver has to wait indefinitely
	// sending value to channel and receiving at the same place will lead to deadlock
	// Check below code

	// ch <- 1
	// fmt.Println(<-ch)

	// output
	// fatal error: all goroutines are asleep - deadlock!

	// goroutine 1 [chan send]:
	// main.main()
	// E:/narendra/golang/topics/concurrency/channels/channels.go:8 +0x36
	// exit status 2

	//So, to avoid deadlock, send in 1 routine and accept in another routine
	// Or, we can have different type of channel

	// func() {
	// 	ch <- 1 // Sender
	// }()
	// fmt.Println(<-ch) // Receiver

	// Here also it failed.
	// Output
	// fatal error: all goroutines are asleep - deadlock!

	// goroutine 1 [chan send]:
	// main.main.func1(...)
	//         E:/narendra/golang/topics/concurrency/channels/channels.go:26
	// main.main()
	//         E:/narendra/golang/topics/concurrency/channels/channels.go:27 +0x37
	// exit status 2

	// Now lets try the same with goroutine

	go func() {
		ch <- 1 // Sender
	}()
	fmt.Println(<-ch) // Receiver

	// Here it worked
	// Output
	// 1

	// Similarly this will also work
	go func() {
		fmt.Println(<-ch)
	}()
	func() {
		ch <- 1
	}()

}
