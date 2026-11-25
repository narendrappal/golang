package main

// Suppose we have 2 channels, trying to send to same routine.
// Ideally we would have to read from one channel and then from other channel one by one
// But we dont know the speed/pace of the data produced to channels.
// Go has select to handle such scenario.
// Which means SELECT one of the result from any channel whoever is ready

func g1(ch chan int) {
	ch <- 1
}
func g2(ch chan int) {
	ch <- 3
}
func main() {
	ch1 := make(chan int)
	ch2 := make(chan 	int)
	go g1(ch1)
	go g2(ch2)
	select {
	case v1 := <-ch1:
		println(v1)
	case v2 := <-ch2:
		println(v2)
	}
}
